/*
Handles the HTMX request that resolves a company, replacing the loading spinner with an
error alert and retry button if the request fails, and handles the actions on the
rendered agent report (pop out into a new window and retry).
*/

const RETRY_EVENT = 'resolve-retry';

const resolveCompany = document.getElementById('resolveCompany');
if (resolveCompany) {
  // Cache the loading spinner so that it can be restored when the request is retried.
  const loading = resolveCompany.innerHTML;

  // Restores the loading spinner and fires the retry event so that the #resolveCompany
  // element reissues its hx-get request.
  function retry() {
    resolveCompany.innerHTML = loading;
    htmx.trigger(resolveCompany, RETRY_EVENT);
  }

  // Opens the agent report card in a new popup window, styled with the page's styles.
  function popoutReport(card) {
    const popup = window.open('', 'daybreakAgentReport', 'popup,width=960,height=800');
    if (!popup) {
      console.warn('could not open agent report window: popup blocked');
      return;
    }

    const doc = popup.document;
    doc.title = `${document.title.replace(/\s*\|.*$/, '')} | Daybreak Agent Report`;

    // Copy the theme from the html element and the stylesheets from the page head.
    const theme = document.documentElement.getAttribute('data-bs-theme');
    if (theme) doc.documentElement.setAttribute('data-bs-theme', theme);

    doc.head.querySelectorAll('link[rel="stylesheet"]').forEach((el) => el.remove());
    document.querySelectorAll('link[rel="stylesheet"]').forEach((link) => {
      const el = doc.createElement('link');
      el.rel = 'stylesheet';
      el.href = link.href;
      doc.head.appendChild(el);
    });

    // Clone the report card into the popup without the pop out button.
    const clone = card.cloneNode(true);
    clone.removeAttribute('id');
    clone.querySelectorAll('[data-action="popout-report"]').forEach((el) => el.remove());

    const container = doc.createElement('div');
    container.classList.add('container-fluid', 'py-4');
    container.appendChild(doc.importNode(clone, true));
    doc.body.replaceChildren(container);
    popup.focus();
  }

  // Delegate clicks on actions in the swapped in content.
  resolveCompany.addEventListener('click', function(e) {
    const action = e.target.closest('[data-action]');
    if (!action || !resolveCompany.contains(action)) return;

    switch (action.dataset.action) {
      case 'retry-resolve':
        retry();
        break;
      case 'popout-report':
        popoutReport(action.closest('.card'));
        break;
    }
  });

  // Renders an error alert with the reason for the failure and a retry button.
  function showError(message) {
    const alert = document.createElement('div');
    alert.setAttribute('role', 'alert');
    alert.classList.add('alert', 'alert-danger', 'd-flex', 'align-items-center', 'justify-content-between');

    const text = document.createElement('div');
    const title = document.createElement('strong');
    title.textContent = 'Could not resolve company: ';
    text.append(title, document.createTextNode(message));

    const retryBtn = document.createElement('button');
    retryBtn.type = 'button';
    retryBtn.dataset.action = 'retry-resolve';
    retryBtn.classList.add('btn', 'btn-sm', 'btn-light', 'ms-3', 'text-nowrap');
    retryBtn.innerHTML = '<i class="fe fe-refresh-cw me-1"></i> Retry';

    alert.append(text, retryBtn);
    resolveCompany.replaceChildren(alert);
  }

  resolveCompany.addEventListener('htmx:responseError', function(e) {
    let message = `Request failed with status ${e.detail.xhr.status}`;
    try {
      const reply = JSON.parse(e.detail.xhr.responseText);
      if (reply && reply.error) message = reply.error;
    } catch (_) {}

    showError(message);
  });

  resolveCompany.addEventListener('htmx:sendError', function() {
    showError('the server could not be reached.');
  });
}
