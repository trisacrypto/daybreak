/*
Handles the HTMX request that resolves a company, replacing the loading spinner with an
error alert and retry button if the request fails.
*/

const RETRY_EVENT = 'resolve-retry';

const resolveCompany = document.getElementById('resolveCompany');
if (resolveCompany) {
  // Cache the loading spinner so that it can be restored when the request is retried.
  const loading = resolveCompany.innerHTML;

  // Renders an error alert with the reason for the failure and a retry button that
  // fires the retry event so the #resolveCompany element reissues its hx-get request.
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
    retryBtn.classList.add('btn', 'btn-sm', 'btn-light', 'ms-3', 'text-nowrap');
    retryBtn.innerHTML = '<i class="fe fe-refresh-cw me-1"></i> Retry';
    retryBtn.addEventListener('click', function() {
      resolveCompany.innerHTML = loading;
      htmx.trigger(resolveCompany, RETRY_EVENT);
    });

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
