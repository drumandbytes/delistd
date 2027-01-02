// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Theme: "auto" follows the OS, "light" and "dark" are explicit. Only an
// explicit choice is stored; auto is the absence of one. Loaded in <head>, so
// the theme is applied before the first paint.
(function () {
    'use strict';
    const KEY = 'delistd-theme';
    const osDark = window.matchMedia('(prefers-color-scheme: dark)');

    function mode() {
        let stored = null;
        try { stored = localStorage.getItem(KEY); } catch (e) { /* storage blocked */ }
        return stored === 'light' || stored === 'dark' ? stored : 'auto';
    }

    function apply() {
        const current = mode();
        const dark = current === 'dark' || (current === 'auto' && osDark.matches);
        document.documentElement.classList.toggle('light', !dark);
        document.querySelectorAll('[data-theme-set]').forEach((b) => {
            const on = b.dataset.themeSet === current;
            b.setAttribute('aria-checked', String(on));
            b.tabIndex = on ? 0 : -1; // a radio group is one tab stop
        });
    }

    window.setThemeMode = function (next) {
        try {
            if (next === 'auto') localStorage.removeItem(KEY);
            else localStorage.setItem(KEY, next);
        } catch (e) { /* storage blocked */ }
        apply();
    };

    osDark.addEventListener('change', apply);
    apply();
    document.addEventListener('DOMContentLoaded', () => {
        document.querySelectorAll('[data-theme-set]').forEach((b) =>
            b.addEventListener('click', () => window.setThemeMode(b.dataset.themeSet)));
        // arrows move between the choices and pick, as in any radio group
        document.querySelectorAll('.theme-switch').forEach((group) => group.addEventListener('keydown', (e) => {
            const rtl = document.documentElement.dir === 'rtl';
            const step = { ArrowDown: 1, ArrowUp: -1, ArrowRight: rtl ? -1 : 1, ArrowLeft: rtl ? 1 : -1 }[e.key];
            if (!step) return;
            e.preventDefault();
            const all = [...group.querySelectorAll('[data-theme-set]')];
            const next = all[(all.indexOf(e.target) + step + all.length) % all.length];
            window.setThemeMode(next.dataset.themeSet);
            next.focus();
        }));
        apply(); // mark the active choice now that the switch exists
    });
})();
