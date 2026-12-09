package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/trisacrypto/daybreak/pkg"
	"github.com/trisacrypto/daybreak/pkg/config"
	"github.com/trisacrypto/daybreak/pkg/db"
	"github.com/trisacrypto/daybreak/pkg/endeavor"
	"github.com/trisacrypto/daybreak/pkg/web/scene"
	"go.opentelemetry.io/otel"
	"go.rtnl.ai/x/probez"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/rlog/console"
	"golang.org/x/oauth2"
)

type Server struct {
	sync.RWMutex
	probez.Handler
	db      *db.DB
	url     *url.URL
	srv     *http.Server
	conf    config.Config
	auth    *oauth2.Config
	errc    chan error
	router  *gin.Engine
	agent   *endeavor.Client
	started time.Time
}

var (
	// tracer creates handler and helper spans for the HTTP server.
	tracer = otel.Tracer("github.com/trisacrypto/daybreak/server")
)

func New() (s *Server, err error) {
	// Create a new server instance
	s = &Server{errc: make(chan error, 1)}

	// Load the configuration from the environment
	if s.conf, err = config.Get(); err != nil {
		return nil, err
	}

	// Configure logging
	// TODO: Move to telemetry
	rlog.SetLevel(s.conf.GetLogLevel())
	opts := &console.Options{
		HandlerOptions: rlog.MergeWithCustomLevels(rlog.WithGlobalLevel(nil)),
	}

	// Create the stdout handler: text or JSON.
	var stdout slog.Handler
	if s.conf.ConsoleLog {
		stdout = console.New(os.Stdout, opts)
	} else {
		stdout = slog.NewJSONHandler(os.Stdout, opts.HandlerOptions)
	}

	// Create the root logger and set it as the default rlog logger.
	rlog.SetDefault(rlog.New(slog.New(stdout)))

	// Handle non-maintenance mode operations
	if !s.conf.Maintenance {
		// Open the database connection
		if s.db, err = db.Open(s.conf.DatabaseDSN()); err != nil {
			return nil, err
		}

		// Create the OAuth2 configuration
		s.auth = s.conf.OAuth2()

		// Create the Endeavor client
		if s.conf.Endeavor.Enabled() {
			if s.agent, err = endeavor.New(s.conf.Endeavor.ClientID, s.conf.Endeavor.ClientSecret); err != nil {
				return nil, err
			}
		}
	}

	// Create a new router
	gin.SetMode(s.conf.Mode)
	s.router = gin.New()
	s.router.RedirectTrailingSlash = true
	s.router.RedirectFixedPath = false
	s.router.HandleMethodNotAllowed = true
	s.router.ForwardedByClientIP = true
	s.router.UseRawPath = false
	s.router.UnescapePathValues = true

	// Trust local proxies (for development)
	// TODO: only do this if the origin is localhost
	s.router.SetTrustedProxies([]string{"127.0.0.1", "::1"})

	if err = s.setupRoutes(); err != nil {
		return nil, err
	}

	// Create the http server
	s.srv = &http.Server{
		Addr:              s.conf.BindAddr,
		Handler:           s.router,
		ErrorLog:          nil,
		ReadHeaderTimeout: s.conf.ReadHeaderTimeout,
		WriteTimeout:      s.conf.WriteTimeout,
		IdleTimeout:       s.conf.IdleTimeout,
	}

	return s, nil
}

func (s *Server) Serve() (err error) {
	// Catch OS signals for graceful shutdowns
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-quit
		s.errc <- s.Shutdown()
	}()

	// Configure the Scene for the UI
	scene.Configure()

	// After rlog.Fatal, run graceful shutdown then exit.
	// NOTE: this is done after the server is fully initialized.
	rlog.SetFatalHook(func() {
		if err := s.Shutdown(); err != nil {
			rlog.ErrorAttrs(context.Background(), "error(s) during fatal shutdown of endeavor server", slog.Any("err", err))
		}
		os.Exit(1)
	})

	// Create a socket to listen on and infer the final URL.
	// NOTE: if the bindaddr is 127.0.0.1:0 for testing, a random port will be assigned,
	// manually creating the listener will allow us to determine which port.
	// When we start listening all incoming requests will be buffered until the server
	// actually starts up in its own go routine below.
	var sock net.Listener
	if sock, err = net.Listen("tcp", s.srv.Addr); err != nil {
		return fmt.Errorf("could not listen on bind addr %s: %s", s.srv.Addr, err)
	}

	// At this point the server is live and healthy, but is not ready.
	s.setURL(sock.Addr())
	s.started = time.Now()
	s.Healthy()

	// Listen for HTTP requests and handle them (liveness requests in particular)
	go func() {
		// Make sure we don't use the external err to avoid data races.
		if serr := s.serve(sock); !errors.Is(serr, http.ErrServerClosed) {
			s.errc <- serr
		}
	}()

	// Now the server is live and ready
	s.Ready()

	rlog.InfoAttrs(context.Background(), "daybreak server started",
		slog.String("url", s.URL().String()),
		slog.Bool("maintenance", s.conf.Maintenance),
		slog.String("version", pkg.Version(false)),
		slog.Bool("endeavor", s.conf.Endeavor.Enabled()),
	)
	return <-s.errc
}

// ServeTLS if a tls configuration is provided, otherwise Serve.
func (s *Server) serve(sock net.Listener) error {
	if s.srv.TLSConfig != nil {
		return s.srv.ServeTLS(sock, "", "")
	}
	return s.srv.Serve(sock)
}

func (s *Server) Shutdown() (err error) {
	rlog.Info("gracefully shutting down the daybreak server")
	s.NotReady()
	defer s.Unhealthy()

	ctx, cancel := context.WithTimeout(context.Background(), s.conf.ShutdownTimeout)
	defer cancel()

	// Shut down the server
	s.srv.SetKeepAlivesEnabled(false)
	if serr := s.srv.Shutdown(ctx); serr != nil {
		err = errors.Join(err, fmt.Errorf("could not shutdown the server: %w", serr))
	}

	if !s.conf.Maintenance {
		if cerr := s.db.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("could not close the database: %w", cerr))
		}
	}

	// log the shutdown just before we shutdown telemetry
	rlog.DebugAttrs(context.Background(), "endeavor server shutdown", slog.Any("err", err))
	return err
}

// URL returns the endpoint of the server as determined by the configuration and the
// socket address and port (if specified).
func (s *Server) URL() *url.URL {
	s.RLock()
	defer s.RUnlock()
	u := *s.url
	return &u
}

func (s *Server) setURL(addr net.Addr) {
	s.Lock()
	defer s.Unlock()

	s.url = &url.URL{
		Scheme: "http",
		Host:   addr.String(),
	}

	if s.srv.TLSConfig != nil {
		s.url.Scheme = "https"
	}

	if tcp, ok := addr.(*net.TCPAddr); ok && tcp.IP.IsUnspecified() {
		s.url.Host = fmt.Sprintf("127.0.0.1:%d", tcp.Port)
	}
}
