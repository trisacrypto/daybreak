import  Alerts from '../modules/alerts.js';
import { isRequestMatch } from '../htmx/helpers.js';

const pageAlerts = new Alerts(document.querySelector('.pageAlerts'), { dismissible: true, autoClose: false });

function clearFormErrors(form) {
  form.querySelectorAll('.is-invalid').forEach((el) => {
    el.classList.remove('is-invalid');
    const feedback = el.parentElement.querySelector('.invalid-feedback');
    if (feedback) feedback.textContent = '';
  });
}

// Marks the input matching the API field name as invalid.
function markFieldError(form, field, message) {
  const el = form.querySelector(`[name="${field}"]`);
  if (!el) return false;
  el.classList.add('is-invalid');
  const feedback = el.parentElement.querySelector('.invalid-feedback');
  if (feedback) feedback.textContent = message;
  return true;
}

const editCompanyForm = document.getElementById('editCompanyForm');
if (editCompanyForm) {
  editCompanyForm.addEventListener('htmx:configRequest', function(e) {
    if (e.detail.parameters.ivms101) {
      let orig = e.detail.parameters.ivms101;
      try {
        e.detail.parameters.ivms101 = JSON.parse(e.detail.parameters.ivms101);
      } catch (err) {
        console.error('Invalid JSON in ivms101 field:', err);
        e.detail.parameters.ivms101 = orig;
      }
    }
  });

  editCompanyForm.addEventListener('htmx:afterRequest', function(e) {
    clearFormErrors(editCompanyForm);
    pageAlerts.clear();

    if (e.detail.successful) {
      if (pageAlerts) {
        pageAlerts.success('','Company successfully updated.', { dismissible: true, autoClose: true });
      }

      // Scroll to the top of the page.
      window.scrollTo({
        top: 0,
        left: 0,
        behavior: "smooth"
      });

      return;
    }

    // Parse the JSON error reply returned for HTMX requests.
    let reply = null;
    try {
      reply = JSON.parse(e.detail.xhr.responseText);
    } catch (_) {
      reply = null;
    }

    const message = (reply && reply.error) || `Request failed with status ${e.detail.xhr.status}`;
    const unmatched = [];
    if (reply && Array.isArray(reply.error_detail)) {
      reply.error_detail.forEach((d) => {
        if (!markFieldError(editCompanyForm, d.field, d.error)) {
          unmatched.push(d.error);
        }
      });
    }

    if (unmatched.length > 0) {
      const body = `<p class="m-0 p-0"><strong>${message}</strong></p><ul class="mb-0 mt-2">${unmatched.map((d) => `<li>${d}</li>`).join('')}</ul>`;
      pageAlerts.content(body, { level: 'danger', dismissible: true, autoClose: true });
    } else {
      pageAlerts.danger("Error: ", message);
    }

    // Scroll to the top of the page.
    window.scrollTo({
      top: 0,
      left: 0,
      behavior: "smooth"
    });
  });
}

/*
Post-event handling when the company-deleted event is fired by the server.
*/
document.body.addEventListener("company-deleted", function(e) {
  window.location.replace("/companies");
});

/*
Handle any htmx errors that are not swapped by the htmx config.
*/
const confirmDeleteModal = document.getElementById('confirmDeleteModal');
document.body.addEventListener("htmx:responseError", function(e) {
  if (isRequestMatch(e, "/v1/companies/[0-9a-f-]{36}", "delete")) {
    let message = `Request failed with status ${e.detail.xhr.status}`;
    try {
      const error = JSON.parse(e.detail.xhr.response);
      if (error.error) message = error.error;
    } catch (_) {}

    if (pageAlerts) {
      pageAlerts.danger("Could not delete company:", message);
    }
    if (confirmDeleteModal) {
      Modal.getOrCreateInstance(confirmDeleteModal).hide();
    }

    // Scroll to the top of the page.
    window.scrollTo({
      top: 0,
      left: 0,
      behavior: "smooth"
    });
  }
});
/*
LEI Lookup Modal: when the modal is opened, configure the HTMX get request using the
company ID from the lookup button's data attribute and trigger the request. While the
request is in flight a loading spinner is displayed. When the modal is closed, any
in-flight request is aborted and the modal is reset to its loading state.
*/
const leiLookupModal = document.getElementById('leiLookupModal');
if (leiLookupModal) {
  const leiLookupResults = leiLookupModal.querySelector('#leiLookupResults');
  const leiLookupLoading = leiLookupResults.innerHTML;

  leiLookupModal.addEventListener('show.bs.modal', function(e) {
    const btn = e.relatedTarget || document.getElementById('leiLookupBtn');
    const companyID = btn?.dataset.companyId;
    if (!companyID) return;

    leiLookupResults.innerHTML = leiLookupLoading;
    leiLookupResults.setAttribute('hx-get', `/v1/companies/${companyID}/lei-lookup`);
    htmx.process(leiLookupResults);
    htmx.trigger(leiLookupResults, 'lei-lookup');
  });

  leiLookupModal.addEventListener('hide.bs.modal', function() {
    htmx.trigger(leiLookupResults, 'htmx:abort');
  });

  leiLookupModal.addEventListener('hidden.bs.modal', function() {
    leiLookupResults.innerHTML = leiLookupLoading;
  });

  leiLookupResults.addEventListener('htmx:responseError', function(e) {
    // Only handle errors from the lookup itself, not from the update form in the partial.
    if (e.detail.elt !== leiLookupResults) return;

    let message = `Request failed with status ${e.detail.xhr.status}`;
    try {
      const error = JSON.parse(e.detail.xhr.response);
      if (error.error) message = error.error;
    } catch (_) {}

    const alert = document.createElement('div');
    alert.className = 'alert alert-danger mb-0';
    alert.setAttribute('role', 'alert');
    alert.textContent = `Could not lookup LEI: ${message}`;
    leiLookupResults.replaceChildren(alert);
  });

  /*
  LEI Lookup Update Form: the form is swapped in with the lookup partial, so its events
  are handled by delegation from the results container.
  */
  const isLookupForm = (e) => e.detail.elt?.id === 'leiLookupForm';

  // Parse the IVMS101 hidden field so that it is sent as JSON rather than a string.
  leiLookupResults.addEventListener('htmx:configRequest', function(e) {
    if (!isLookupForm(e) || !e.detail.parameters.ivms101) return;
    try {
      e.detail.parameters.ivms101 = JSON.parse(e.detail.parameters.ivms101);
    } catch (err) {
      console.error('Invalid JSON in ivms101 field:', err);
    }
  });

  leiLookupResults.addEventListener('htmx:afterRequest', function(e) {
    if (!isLookupForm(e)) return;

    const lookupForm = e.detail.elt;
    const lookupAlerts = new Alerts(lookupForm.querySelector('.leiLookupAlerts'), { dismissible: true, autoClose: false });
    clearFormErrors(lookupForm);
    lookupAlerts.clear();

    if (e.detail.successful) {
      // Reload the edit form fields with the values that were saved.
      if (editCompanyForm) {
        clearFormErrors(editCompanyForm);
        ['name', 'lei', 'country', 'ivms101'].forEach((field) => {
          const src = lookupForm.querySelector(`[name="${field}"]`);
          const dst = editCompanyForm.querySelector(`[name="${field}"]`);
          if (src && dst) dst.value = src.value;
        });
      }

      Modal.getOrCreateInstance(leiLookupModal).hide();
      pageAlerts.clear();
      pageAlerts.success('', 'Company successfully updated from LEI lookup.', { dismissible: true, autoClose: true });
      window.scrollTo({ top: 0, left: 0, behavior: 'smooth' });
      return;
    }

    // Parse the JSON error reply and mark any field errors on the lookup form.
    let reply = null;
    try {
      reply = JSON.parse(e.detail.xhr.responseText);
    } catch (_) {
      reply = null;
    }

    const message = (reply && reply.error) || `Request failed with status ${e.detail.xhr.status}`;
    const unmatched = [];
    if (reply && Array.isArray(reply.error_detail)) {
      reply.error_detail.forEach((d) => {
        if (!markFieldError(lookupForm, d.field, d.error)) {
          unmatched.push(d.error);
        }
      });
    }

    if (unmatched.length > 0) {
      const body = `<p class="m-0 p-0"><strong>${message}</strong></p><ul class="mb-0 mt-2">${unmatched.map((d) => `<li>${d}</li>`).join('')}</ul>`;
      lookupAlerts.content(body, { level: 'danger', dismissible: true, autoClose: false });
    } else {
      lookupAlerts.danger('Error: ', message);
    }
  });
}
