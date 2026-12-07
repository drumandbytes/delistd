// Settings page: the buttons that act without leaving the page.
(function () {
    'use strict';
    const csrf = () => document.querySelector('meta[name="csrf-token"]')?.content || '';
    const esc = (text) => {
        const el = document.createElement('div');
        el.textContent = text;
        return el.innerHTML;
    };

    // show or hide a form (the inbox editor)
    document.querySelectorAll('[data-toggle]').forEach((btn) =>
        btn.addEventListener('click', () => document.querySelector(btn.dataset.toggle).classList.toggle('hidden')));
    document.querySelectorAll('[data-hide]').forEach((btn) =>
        btn.addEventListener('click', () => document.querySelector(btn.dataset.hide).classList.add('hidden')));

    document.querySelectorAll('[data-delete-profile]').forEach((btn) => btn.addEventListener('click', async () => {
        const id = btn.dataset.deleteProfile;
        if (!confirm(t('Remove profile "{}"? This does not delete its existing send history - just the profile itself.', id))) return;
        try {
            const resp = await fetch('/settings/profiles/' + encodeURIComponent(id) + '/delete', {method: 'POST', headers: {'X-CSRF-Token': csrf()}});
            if (resp.ok) {
                window.location.href = '/settings';
            } else {
                alert(t('Failed to delete profile: {}', await resp.text()));
            }
        } catch (err) {
            alert(t('Network error: {}', err.message));
        }
    }));

    const clear = document.getElementById('clear-history-btn');
    if (clear) clear.addEventListener('click', async () => {
        const what = [...document.querySelectorAll('input[name="clear"]:checked')].map((c) => c.value);
        const result = document.getElementById('danger-zone-result');
        if (!what.length) {
            result.innerHTML = '<div class="alert alert-error">' + esc(t('Select what to clear first.')) + '</div>';
            return;
        }
        const names = {requests: t('ALL send history (sent + failed + pending records)'), accounts: t('ALL account checklist marks')};
        if (!confirm(t('Delete {} for this profile? This cannot be undone. Your broker database and settings are not affected.', what.map((w) => names[w]).join(' + ')))) return;
        clear.disabled = true;
        clear.textContent = t('Clearing...');
        try {
            const resp = await fetch('/api/history?what=' + what.join(','), {method: 'DELETE', headers: {'X-CSRF-Token': csrf()}});
            const data = await resp.json();
            if (!resp.ok) throw new Error(data.error || t('Failed to clear history'));
            result.innerHTML = `<div class="alert alert-success">${esc(data.message)}.</div>`;
        } catch (err) {
            result.innerHTML = `<div class="alert alert-error">${esc(t('Error: {}', err.message))}</div>`;
        }
        clear.disabled = false;
        clear.innerHTML = window.clearHistoryLabel;
    });
})();
