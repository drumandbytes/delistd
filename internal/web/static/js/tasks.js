// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// A row shows when its type matches the filter; finished rows only under
// "completed", and "all" means every row that is not finished.
(function () {
    'use strict';
    let current = 'all';

    function filterItems(type) {
        current = type;
        document.querySelectorAll('.filter-btn').forEach((btn) => btn.classList.toggle('active', btn.dataset.filter === type));
        for (const item of document.querySelectorAll('.action-item')) {
            const finished = item.dataset.status === 'completed';
            const show = type === 'completed' ? finished : !finished && (type === 'all' || item.dataset.type === type);
            item.classList.toggle('hidden', !show);
        }
        const more = document.getElementById('more-items');
        if (more) {
            const cut = more.dataset.more.split(' ');
            more.classList.toggle('hidden', !(type === 'all' ? cut.some((k) => k !== 'completed') : cut.includes(type)));
        }
    }

    // delegated: #tasks-live is replaced after every row action
    document.addEventListener('click', (e) => {
        const el = e.target.closest('[data-filter-set]');
        if (el) filterItems(el.dataset.filterSet);
    });
    document.addEventListener('keydown', (e) => {
        const el = e.target.closest('[data-filter-set][role="button"]');
        if (el && (e.key === 'Enter' || e.key === ' ')) {
            e.preventDefault();
            filterItems(el.dataset.filterSet);
        }
    });
    document.body.addEventListener('htmx:afterSettle', (e) => {
        if (e.detail.target.id === 'tasks-live') filterItems(current);
    });
})();
