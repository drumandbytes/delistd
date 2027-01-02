// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// The brokers page: following a send's progress, and keeping the
// list in step. Job tracking itself is window.delistdJobPoll (layout.html);
// this reacts to its "delistd:job-update" events.
(function () {
    'use strict';

    const $ = (id) => document.getElementById(id);
    // the two icons drawn into the progress card come from <template id="broker-icons">
    const icon = (k) => $('broker-icons').content.querySelector(`[data-k="${k}"]`).innerHTML;
    const progressArea = () => $('send-progress');
    let lastSeenBrokerId = null;

    // the filter bar is a form, so a refresh sends its current values and the
    // search and filters survive it
    const refreshList = () => htmx.ajax('GET', '/api/brokers', {target: '#broker-list', swap: 'innerHTML', source: '#broker-filters'});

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

    // sends with no final reply from the mail server, shown apart from failures
    const maybeSent = job => job.unconfirmed ? ` ${t('May have been sent')}: ${job.unconfirmed}` : '';

    function showProgress(job) {
        if ($('current-broker')) $('current-broker').textContent = job.current_broker ? t('Sending to: {}', job.current_broker) : '';
        if ($('progress-bar')) $('progress-bar').style.width = job.progress + '%';
        if ($('progress-text')) {
            $('progress-text').textContent = t('{} of {} complete ({} sent, {} failed)', job.sent + job.failed, job.total, job.sent, job.failed - (job.unconfirmed || 0)) + maybeSent(job);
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
                            <p class="text-sm mt-2 text-secondary">${esc(t('{} companies left. They go out with the next automatic run ({}), or press Review and send again tomorrow.', left, '\u0001')).replace('\u0001', `<a href="/settings#automation" class="underline">${esc(t('Settings → Automation'))}</a>`)}</p>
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
                    <strong>${esc(cancelled ? t('Cancelled!') : t('Complete!'))}</strong> ${esc(t('Sent {} emails ({} failed).', job.sent, job.failed - (job.unconfirmed || 0)) + maybeSent(job))}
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
            if (job.failed > (job.unconfirmed || 0)) $('retry-failed-btn')?.classList.remove('hidden');
            refreshList(); // catches anything the per-row updates missed (several brokers within one poll)
        }
    }

    // the advanced filters, as the form fields the bulk endpoints read
    const bulkParams = () => ({
        search: $('broker-search').value,
        category: document.querySelector('[name="category"]').value,
        region: document.querySelector('[name="region"]').value,
        status: $('hand-status').value,
        broker_ids: $('hand-broker-ids').value,
        exclude_ids: $('hand-exclude-ids').value,
    });

    async function postJSON(url, params) {
        const resp = await fetch(url, {
            method: 'POST',
            headers: {'Content-Type': 'application/x-www-form-urlencoded'},
            body: new URLSearchParams(params),
        });
        const data = await resp.json();
        if (!resp.ok) throw new Error(data.error || t('Failed to start sending'));
        return data;
    }

    // `mark-sent --dry-run` (preview only) and `mark-sent` (after a count confirm)
    async function markAll(previewOnly) {
        try {
            const d = await postJSON('/api/mark-sent', {...bulkParams(), preview: 'true'});
            const names = d.names.join(', ') + (d.total > d.names.length ? ', ...' : '');
            if (previewOnly) {
                showMessage(`<div class="alert alert-info">${esc(t('Preview: Mark all shown as sent would record {} brokers as sent by hand: {}. Nothing was saved.', d.total, names))}</div>`);
                return;
            }
            if (!confirm(t('Record {} brokers as sent by hand, starting with {}? Nothing is emailed. This only adds them to your history.', d.total, names))) return;
            const done = await postJSON('/api/mark-sent', bulkParams());
            showMessage(`<div class="alert alert-success">${esc(t('Recorded {} brokers as sent by hand.', done.recorded))} <a href="/brokers" class="underline ml-2">${esc(t('Refresh page'))}</a></div>`);
            refreshList();
        } catch (err) {
            showError(err.message);
        }
    }

    // the filter bar's current values, empty ones left out
    function filterParams(keys) {
        const f = new FormData($('broker-filters'));
        return new URLSearchParams(keys.filter((k) => f.get(k)).map((k) => [k, f.get(k)]));
    }

    // the drafts link follows the page's current filter, like `delistd draft --region ...`
    function draftsURL() {
        const p = filterParams(['search', 'category', 'region', 'status', 'all_countries']);
        if ($('hand-broker-ids').value.trim()) p.set('broker_ids', $('hand-broker-ids').value);
        if ($('hand-exclude-ids').value.trim()) p.set('exclude_ids', $('hand-exclude-ids').value);
        return '/export/drafts.zip?' + p;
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
        if (e.target.closest('[data-cancel-job]')) cancelJob();
        else if (e.target.closest('[data-mark-all]')) markAll(false);
        else if (e.target.closest('[data-mark-preview]')) markAll(true);
        else {
            const drafts = e.target.closest('[data-drafts-link]');
            if (drafts) drafts.href = draftsURL();
            const send = e.target.closest('[data-send-link]');
            if (send) send.href = '/send?' + filterParams(['search', 'category', 'region']);
        }
    });

    window.addEventListener('delistd:job-update', (e) => onJobUpdate(e.detail));

    // The review page sends the browser here with ?job=<id>. A short job may be
    // over by now, so follow it by id and not only while it is the active one.
    document.addEventListener('DOMContentLoaded', () => {
        const url = new URL(location);
        const id = url.searchParams.get('job');
        if (id) {
            url.searchParams.delete('job');
            history.replaceState(null, '', url);
            window.delistdJobPoll.start(id);
        }
        // the review page links to the by-hand steps
        if (location.hash === '#by-hand') $('by-hand').open = true;
    });

    // a search/filter re-render replaces the rows: keep "Check if listed"
    // panels open for brokers that are still listed (no JS: they start closed)
    let openChecks = [];
    document.body.addEventListener('htmx:beforeSwap', (e) => {
        if (e.detail.target.id !== 'broker-list') return;
        openChecks = [...e.detail.target.querySelectorAll('.check-cell details[open]')]
            .map((d) => d.closest('.check-cell').id);
    });
    document.body.addEventListener('htmx:afterSwap', (e) => {
        if (e.detail.target.id !== 'broker-list') return;
        for (const id of openChecks) {
            const d = document.getElementById(id)?.querySelector('details');
            if (d) d.open = true;
        }
        openChecks = [];
    });

    // hx-confirm is not translated, so a row's Send asks here in the user's
    // language; the attribute stays as the fallback
    document.body.addEventListener('htmx:confirm', (e) => {
        const name = e.target.dataset.sendOne;
        if (!name) return;
        e.preventDefault();
        if (confirm(t('Email {} now?', name))) e.detail.issueRequest(true);
    });

    // a row's Send refusal (cooldown, daily limit, a running send) is a 4xx
    // with a message: show it in the row instead of dropping it
    document.body.addEventListener('htmx:beforeSwap', (e) => {
        const status = e.detail.xhr.status;
        if (e.detail.target.id.startsWith('status-') && status >= 400 && status < 500) {
            e.detail.shouldSwap = true;
        }
    });
})();
