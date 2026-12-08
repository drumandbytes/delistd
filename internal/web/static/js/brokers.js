// The brokers page: starting a send, following its progress, and keeping the
// list in step. Job tracking itself is window.delistdJobPoll (layout.html);
// this reacts to its "delistd:job-update" events.
(function () {
    'use strict';

    const $ = (id) => document.getElementById(id);
    // the two icons drawn into the progress card come from <template id="broker-icons">
    const icon = (k) => $('broker-icons').content.querySelector(`[data-k="${k}"]`).innerHTML;
    const progressArea = () => $('send-all-progress');
    let lastSeenBrokerId = null;

    // the filter bar is a form, so a refresh sends its current values and the
    // search and filters survive it
    const refreshList = () => htmx.ajax('GET', '/api/brokers', {target: '#broker-list', swap: 'innerHTML', source: '#broker-filters'});

    const buttons = {
        retry: {btn: 'retry-failed-btn', text: 'retry-failed-text', spinner: 'retry-failed-spinner', label: 'Retry Failed'},
        all: {btn: 'send-all-btn', text: 'send-all-text', spinner: 'send-all-spinner', label: 'Send to All'},
    };

    function setDisabled(disabled) {
        for (const b of Object.values(buttons)) {
            const el = $(b.btn);
            if (el) el.disabled = disabled;
        }
    }

    function resetButtons() {
        setDisabled(false);
        for (const b of Object.values(buttons)) {
            if ($(b.text)) $(b.text).textContent = t(b.label);
            if ($(b.spinner)) $(b.spinner).classList.add('hidden');
        }
    }

    function showProgressCard() {
        progressArea().innerHTML = `
            <div class="card p-4">
                <div class="flex items-center justify-between mb-2">
                    <span class="font-medium text-primary">${esc(t('Sending emails...'))}</span>
                    <button data-cancel-job class="btn btn-ghost text-sm py-1 px-3 text-error">${esc(t('Cancel'))}</button>
                </div>
                <div id="current-broker" class="text-sm text-secondary mb-2"></div>
                <div class="w-full rounded-full h-2 mb-2 bg-elevated">
                    <div id="progress-bar" class="h-2 rounded-full transition-all progress-fill"></div>
                </div>
                <div id="progress-text" class="text-xs text-muted">${esc(t('{} of {} complete ({} sent, {} failed)', 0, 0, 0, 0))}</div>
            </div>`;
    }

    function showProgress(job) {
        if ($('current-broker')) $('current-broker').textContent = job.current_broker ? t('Sending to: {}', job.current_broker) : '';
        if ($('progress-bar')) $('progress-bar').style.width = job.progress + '%';
        if ($('progress-text')) {
            $('progress-text').textContent = t('{} of {} complete ({} sent, {} failed)', job.sent + job.failed, job.total, job.sent, job.failed);
        }
    }

    function showMessage(html) { progressArea().innerHTML = html; }

    function showError(message) {
        showMessage(`<div class="alert alert-error"><strong>${esc(t('Error:'))}</strong> ${esc(message)}</div>`);
    }

    const refreshLink = () => `<a href="/brokers" class="underline">${esc(t('Refresh page'))}</a>`;
    const settingsLink = (href, text) => `<a href="${href}" class="text-accent hover:underline">${esc(text)}</a>`;

    function showLost() {
        showMessage(`
            <div class="alert alert-warning px-4 py-3 rounded">
                <strong>${esc(t('Lost track of this send.'))}</strong> ${esc(t('It may have finished, or you switched profiles mid-send. {} to check the latest status.', '\u0001')).replace('\u0001', refreshLink())}
            </div>`);
    }

    function showFinished(job) {
        const left = job.total - job.sent - job.failed;
        if (job.error_type === 'auth') {
            showMessage(`
                <div class="alert alert-error">
                    <div class="flex items-start gap-3">
                        ${icon("warning")}
                        <div>
                            <h3 class="font-semibold text-primary">${esc(t('Email Authentication Failed'))}</h3>
                            <p class="text-sm mt-1">${esc(t('Sent {} emails before stopping. Your email provider blocked further sends.', job.sent))}</p>
                            <div class="mt-3 p-3 rounded bg-surface border">
                                <p class="font-medium mb-2 text-primary">${esc(t('What to do:'))}</p>
                                <ol class="text-sm space-y-1 list-decimal list-inside text-secondary">
                                    <li>${esc(t('Check your email account for security alerts'))}</li>
                                    <li>${esc(t('Generate a new app password with your provider and update it in {}', '\u0001')).replace('\u0001', settingsLink('/settings', t('Settings')))}</li>
                                    <li>${esc(t('Wait 24 hours before trying again (rate limits reset daily)'))}</li>
                                    <li>${esc(t('Check your {} - some providers cap how many emails an app password can send per day', '\u0001')).replace('\u0001', settingsLink('/settings', t('SMTP settings')))}</li>
                                </ol>
                            </div>
                            <p class="text-sm mt-3 text-secondary">
                                <strong>${esc(t('{} brokers remaining.', left))}</strong> ${esc(t('Filter by "Pending" status to send to them later.'))}
                            </p>
                        </div>
                    </div>
                </div>`);
        } else if (job.status === 'paused') {
            showMessage(`
                <div class="alert alert-info">
                    <div class="flex items-start gap-3">
                        ${icon("clock")}
                        <div>
                            <h3 class="font-semibold text-primary">${esc(t('Daily Limit Reached'))}</h3>
                            <p class="text-sm mt-1">${esc(t('Sent {} emails today.', job.sent))}</p>
                            <p class="text-sm mt-2 text-secondary">${esc(t('{} brokers left. They go out with the next automatic run ({}), or click Send all again tomorrow.', left, '\u0001')).replace('\u0001', `<a href="/settings#automation" class="underline">${esc(t('Settings → Automation'))}</a>`)}</p>
                        </div>
                    </div>
                </div>`);
        } else if (job.error_type === 'profile') {
            showMessage(`
                <div class="alert alert-error px-4 py-3 rounded">${esc(job.error)}
                    <a href="/brokers" class="underline ml-2">${esc(t('Refresh page'))}</a>
                </div>`);
        } else {
            const cancelled = job.status === 'cancelled';
            showMessage(`
                <div class="alert ${cancelled ? 'alert-warning' : 'alert-success'} px-4 py-3 rounded">
                    <strong>${esc(cancelled ? t('Cancelled!') : t('Complete!'))}</strong> ${esc(t('Sent {} emails ({} failed).', job.sent, job.failed))}
                    <a href="/brokers" class="underline ml-2">${esc(t('Refresh page'))}</a>
                </div>`);
        }
    }

    // During a send only the row that just finished is refreshed, not the
    // whole ~700-row table on every poll.
    function refreshRow(brokerId) {
        if (!$('status-' + brokerId)) return; // not in the current view; the refresh at the end covers it
        htmx.ajax('GET', `/api/brokers/${brokerId}/status`, {target: '#status-' + brokerId, swap: 'innerHTML'});
    }

    function onJobUpdate(job) {
        // build the card on the first update, whatever its status: the job may
        // have finished before this page's first poll
        if (!$('progress-bar')) showProgressCard();

        if (job.status === 'error' && job.error_type === 'lost') {
            // polling failed (the job vanished: a profile switch, or it aged
            // out), so there is no real progress to show
            showLost();
            resetButtons();
            refreshList();
            return;
        }

        showProgress(job);
        if (job.current_broker_id && job.current_broker_id !== lastSeenBrokerId) {
            if (lastSeenBrokerId) refreshRow(lastSeenBrokerId);
            lastSeenBrokerId = job.current_broker_id;
        }

        if (job.status !== 'running') {
            if (lastSeenBrokerId) {
                refreshRow(lastSeenBrokerId);
                lastSeenBrokerId = null;
            }
            showFinished(job);
            resetButtons();
            refreshList(); // catches anything the per-row updates missed (several brokers within one poll)
        }
    }

    // "failed" is the Retry Failed button: only brokers whose last attempt
    // failed. With no argument the "Advanced send filters" status applies.
    async function startSendAll(statusOverride) {
        const b = statusOverride === 'failed' ? buttons.retry : buttons.all;
        setDisabled(true);
        $(b.text).textContent = t('Starting...');
        $(b.spinner).classList.remove('hidden');

        const status = statusOverride || $('send-status').value;
        if (status === 'all' && !confirm(t('Send to all matching brokers regardless of send history?'))) {
            resetButtons();
            return;
        }
        const params = {
            search: $('broker-search').value,
            category: document.querySelector('[name="category"]').value,
            region: document.querySelector('[name="region"]').value,
            status,
            broker_ids: $('send-broker-ids').value,
            exclude_ids: $('send-exclude-ids').value,
        };

        try {
            const resp = await fetch('/api/send-all', {
                method: 'POST',
                headers: {'Content-Type': 'application/x-www-form-urlencoded'},
                body: new URLSearchParams(params),
            });
            const data = await resp.json();
            if (!resp.ok) {
                showError(data.error || t('Failed to start sending'));
                resetButtons();
                return;
            }
            showProgressCard();
            window.delistdJobPoll.start(data.job_id);
        } catch (err) {
            showError(t('Network error: {}', err.message));
            resetButtons();
        }
    }

    async function cancelJob() {
        const jobId = window.delistdJobPoll.jobId;
        if (!jobId) return;
        try {
            await fetch(`/api/job/${jobId}/cancel`, {method: 'POST'});
        } catch (err) {
            console.error('Error cancelling job:', err);
        }
    }

    // delegated: the cancel button is drawn into the progress card
    document.addEventListener('click', (e) => {
        const send = e.target.closest('[data-send-all]');
        if (send) startSendAll(send.dataset.sendAll || undefined);
        else if (e.target.closest('[data-cancel-job]')) cancelJob();
    });

    window.addEventListener('delistd:job-update', (e) => onJobUpdate(e.detail));

    // a row's Send refusal (cooldown, daily limit, a running send) is a 4xx
    // with a message: show it in the row instead of dropping it
    document.body.addEventListener('htmx:beforeSwap', (e) => {
        const status = e.detail.xhr.status;
        if (e.detail.target.id.startsWith('status-') && status >= 400 && status < 500) {
            e.detail.shouldSwap = true;
        }
    });
})();
