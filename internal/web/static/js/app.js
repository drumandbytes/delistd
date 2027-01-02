// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

(function () {
    'use strict';

    // t(key, ...args): the page's translation of an English UI string; {} is
    // filled from args. The strings sit in <template id="js-strings"> in the
    // layout, which the server translates along with the rest of the page.
    const strings = {};
    document.querySelectorAll('#js-strings')[0]?.content.querySelectorAll('[data-k]').forEach((el) => {
        strings[el.dataset.k] = el.textContent;
    });
    // HTML-escape text for innerHTML; page scripts call it from handlers.
    window.esc = (text) => {
        const el = document.createElement('div');
        el.textContent = text;
        return el.innerHTML;
    };
    window.t = (key, ...args) => args.reduce((s, a) => s.replace('{}', () => a), strings[key] || key);

    document.addEventListener('DOMContentLoaded', () => {
        document.querySelectorAll('dialog[data-autoshow]').forEach((d) => d.showModal());
        // a rejected form: go to the first field to correct
        document.querySelector('[aria-invalid="true"]')?.focus();
        // the mail-app link follows the edited subject and message
        document.querySelectorAll('a[data-mailto]').forEach((a) => {
            const form = a.closest('form');
            const sync = () => {
                const enc = (v) => encodeURIComponent(v);
                a.href = 'mailto:' + enc(a.dataset.mailto).replace(/%40/g, '@') +
                    '?subject=' + enc(form.elements.subject.value) + '&body=' + enc(form.elements.body.value);
            };
            form.addEventListener('input', sync);
            sync();
        });

        const menu = document.querySelector('.mobile-menu');
        if (menu) {
            const nav = document.getElementById('mobile-nav');
            const setOpen = (open) => {
                nav.classList.toggle('hidden', !open);
                menu.setAttribute('aria-expanded', String(open));
            };
            menu.addEventListener('click', () => setOpen(nav.classList.contains('hidden')));
            const isOpen = () => menu.getAttribute('aria-expanded') === 'true';
            document.addEventListener('keydown', (e) => {
                if (e.key === 'Escape' && isOpen()) { setOpen(false); menu.focus(); }
            });
            // tabbing past the last link closes it
            nav.addEventListener('focusout', (e) => {
                if (e.relatedTarget && e.relatedTarget !== menu && !nav.contains(e.relatedTarget)) setOpen(false);
            });
            // the button is hidden once the links fit the bar (rotation, split view)
            window.addEventListener('resize', () => { if (!menu.offsetParent) setOpen(false); });
        }

        document.querySelectorAll('select[data-autosubmit]').forEach((sel) =>
            sel.addEventListener('change', () => sel.form.submit()));
    });

    // Clicking a .copy-field copies its data-value and flashes it green for half a second.
    document.addEventListener('click', async (e) => {
        const field = e.target.closest('.copy-field');
        if (!field) return;
        try {
            await navigator.clipboard.writeText(field.dataset.value);
            field.classList.add('tint-success');
            setTimeout(() => field.classList.remove('tint-success'), 500);
        } catch (err) {
            console.error('Failed to copy:', err);
        }
    });

    // The manual-send page's "Copy email text" button.
    document.addEventListener('click', async (e) => {
        const btn = e.target.closest('[data-copy-email]');
        if (!btn) return;
        const text = 'To: ' + btn.dataset.to + '\nSubject: ' + btn.dataset.subject + '\n\n' +
            document.getElementById('email-body').textContent;
        try {
            await navigator.clipboard.writeText(text);
        } catch (err) {
            console.error('Failed to copy:', err);
            return;
        }
        const orig = btn.textContent;
        btn.textContent = t('Copied');
        setTimeout(() => { btn.textContent = orig; }, 1500);
    });

    // An HTMX target marked data-swap-errors shows a 500 fragment instead of keeping the old content.
    document.body.addEventListener('htmx:beforeSwap', (e) => {
        if (e.detail.xhr.status === 500 && e.detail.target.hasAttribute('data-swap-errors')) e.detail.shouldSwap = true;
    });

    // A swapped-in copy of a section starts with its folds closed: reopen the ones that were open.
    let openFolds = [];
    document.body.addEventListener('htmx:beforeSwap', (e) => {
        openFolds = [...e.detail.target.querySelectorAll('details[id][open]')].map((d) => d.id);
    });
    document.body.addEventListener('htmx:afterSettle', () => {
        openFolds.forEach((id) => { const d = document.getElementById(id); if (d) d.open = true; });
        openFolds = [];
    });

    // The tab title carries the To do count, also after a swap updated it.
    const titleCount = () => {
        const n = Number(document.getElementById('todo-count')?.textContent);
        document.title = (n ? `(${n}) ` : '') + document.title.replace(/^\(\d+\) /, '');
    };
    titleCount();
    document.body.addEventListener('htmx:afterSettle', titleCount);

    // Job polling. The job runs on the server whatever is watching it. A page
    // that starts a job calls window.delistdJobPoll.start(id) and listens for
    // the "delistd:job-update" event on window, so there is one poll loop per
    // page and not one per script.
    let jobId = null;
    let timer = null;

    function showIndicator(job) {
        const el = document.getElementById('global-job-indicator');
        const text = document.getElementById('global-job-indicator-text');
        if (!el || !text) return;
        const running = job && job.status === 'running';
        if (running) text.textContent = el.title = t('Sending {}/{}', job.sent + job.failed, job.total);
        el.classList.toggle('hidden', !running);
        el.classList.toggle('flex', running);
    }

    function stop() {
        if (timer) clearInterval(timer);
        timer = null;
    }

    async function poll() {
        if (!jobId) return;
        try {
            const resp = await fetch(`/api/job/${jobId}/status`);
            if (!resp.ok) {
                // gone from this profile's view (switched profile, aged out):
                // stop, and tell the page so no card hangs "in progress"
                stop();
                showIndicator(null);
                window.dispatchEvent(new CustomEvent('delistd:job-update', {detail: {id: jobId, status: 'error', error_type: 'lost'}}));
                return;
            }
            const job = await resp.json();
            showIndicator(job);
            window.dispatchEvent(new CustomEvent('delistd:job-update', {detail: job}));
            if (job.status !== 'running') stop();
        } catch (err) {
            console.error('job poll error:', err);
        }
    }

    function start(id) {
        jobId = id;
        stop();
        poll();
        timer = setInterval(poll, 1500);
    }

    window.delistdJobPoll = {start, stop, get jobId() { return jobId; }};

    document.addEventListener('DOMContentLoaded', async () => {
        try {
            const data = await (await fetch('/api/job/active')).json();
            if (data.job && data.job.status === 'running') start(data.job.id);
        } catch (err) {
            console.error('active job check failed:', err);
        }
    });
})();
