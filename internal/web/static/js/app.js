// Behaviour every page shares: CSRF on HTMX requests, the phone menu, the
// profile switcher, and polling of a running send job so it stays visible
// wherever you navigate.
(function () {
    'use strict';

    // t(key, ...args): the page's translation of an English UI string; {} is
    // filled from args. The strings sit in <template id="js-strings"> in the
    // layout, which the server translates along with the rest of the page.
    const strings = {};
    document.querySelectorAll('#js-strings')[0]?.content.querySelectorAll('[data-k]').forEach((el) => {
        strings[el.dataset.k] = el.textContent;
    });
    window.t = (key, ...args) => args.reduce((s, a) => s.replace('{}', () => a), strings[key] || key);

    document.addEventListener('DOMContentLoaded', () => {
        document.querySelectorAll('dialog[data-autoshow]').forEach((d) => d.showModal());
        // the mail-app link follows the edited subject and message
        document.querySelectorAll('a[data-mailto]').forEach((a) => {
            const form = a.closest('form');
            const sync = () => {
                const enc = (v) => encodeURIComponent(v);
                a.href = 'mailto:' + enc(a.dataset.mailto).replace('%40', '@') +
                    '?subject=' + enc(form.elements.subject.value) + '&body=' + enc(form.elements.body.value);
            };
            form.addEventListener('input', sync);
            sync();
        });
        const token = document.querySelector('meta[name="csrf-token"]');
        if (token) {
            document.body.addEventListener('htmx:configRequest', (evt) => {
                evt.detail.headers['X-CSRF-Token'] = token.content;
            });
        }

        const menu = document.querySelector('.mobile-menu');
        if (menu) {
            menu.addEventListener('click', () => {
                const nav = document.getElementById('mobile-nav');
                const wasOpen = !nav.classList.contains('hidden');
                nav.classList.toggle('hidden');
                menu.setAttribute('aria-expanded', String(!wasOpen));
            });
        }

        document.querySelectorAll('select[data-autosubmit]').forEach((sel) =>
            sel.addEventListener('change', () => sel.form.submit()));
    });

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
        if (running) text.textContent = t('Sending {}/{}', job.sent + job.failed, job.total);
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
