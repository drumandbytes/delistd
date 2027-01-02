// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// History page: "Clear Failed" deletes the failed requests after a confirmation.
(function () {
    'use strict';
    const btn = document.getElementById('clear-failed-btn');
    const result = document.getElementById('clear-result');
    if (!btn) return;
    const label = btn.innerHTML;

    function show(kind, html) {
        result.innerHTML = `<div class="alert alert-${kind}">${html}</div>`;
    }

    btn.addEventListener('click', async () => {
        if (!confirm(t('Delete all failed records? This cannot be undone.'))) return;
        btn.disabled = true;
        btn.textContent = t('Clearing...');
        try {
            const resp = await fetch('/api/history/failed', {method: 'DELETE'});
            const data = await resp.json();
            if (!resp.ok) throw new Error(data.error || t('Failed to clear records'));
            show('success', `${esc(data.message)}. <a href="/brokers/history" class="underline">${esc(t('Refresh page'))}</a>`);
        } catch (err) {
            show('error', esc(t('Error: {}', err.message)));
        }
        btn.disabled = false;
        btn.innerHTML = label;
    });
})();
