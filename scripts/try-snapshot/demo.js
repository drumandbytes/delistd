// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

(function () {
  'use strict';
  var root = '/try/';
  var langs = {};
  document.querySelectorAll('select[name=lang] option').forEach(function (o) { langs[o.value] = 1; });
  var m = location.pathname.slice(root.length).split('/');
  var lang = langs[m[0]] ? m.shift() : 'en';
  var page = m.join('/');
  var base = root + (lang === 'en' ? '' : lang + '/');
  var T = {};

  function $(s, r) { return (r || document).querySelector(s); }
  function esc(s) { return String(s).replace(/[&<>"']/g, function (c) { return '&#' + c.charCodeAt(0) + ';'; }); }

  var timer;
  function toast(msg) {
    var t = $('.demo-toast');
    if (!t) { t = document.createElement('div'); t.className = 'demo-toast'; t.setAttribute('role', 'status'); document.body.appendChild(t); }
    t.textContent = msg || T.toast;
    t.hidden = false;
    clearTimeout(timer);
    timer = setTimeout(function () { t.hidden = true; }, 3500);
  }

  // app.js polls the API; there is none here.
  var realFetch = window.fetch;
  window.fetch = function (u, o) {
    if (typeof u === 'string' && u.indexOf('/api/') === 0) return Promise.resolve(new Response('{}', { headers: { 'Content-Type': 'application/json' } }));
    return realFetch.call(window, u, o);
  };

  document.addEventListener('submit', function (e) {
    e.preventDefault();
    if (!e.target.querySelector('input[name=q]')) toast();
  }, true);
  document.addEventListener('click', function (e) {
    if (e.target.closest('input,select,textarea,label')) return;
    var el = e.target.closest('[hx-post],[hx-delete],[hx-get],[data-send-all],[data-send-preview],[data-demo-off],button[type=submit]');
    if (el && !el.closest('.demo-bar,.tour-card')) { e.preventDefault(); e.stopPropagation(); toast(); }
  }, true);
  document.addEventListener('change', function (e) {
    var sel = e.target.closest('select[name=lang]');
    if (sel) { e.stopPropagation(); location.href = root + (sel.value === 'en' ? '' : sel.value + '/') + page; return; }
    if (e.target.closest('#broker-filters,form[action="/accounts"]')) return;
    if (e.target.closest('form')) toast();
  }, true);

  function load(name) {
    return fetch(root + 'static/data/' + name + '.json').then(function (r) { return r.json(); });
  }
  function debounce(fn) { var t; return function () { clearTimeout(t); t = setTimeout(fn, 120); }; }

  // Brokers: search the whole list on the client.
  var bf = $('#broker-filters');
  if (bf) {
    var list = $('#broker-list'), rowsOf = null;
    var run = debounce(function () {
      (rowsOf ? Promise.resolve(rowsOf) : load('brokers')).then(function (all) {
        rowsOf = all;
        var q = ($('#broker-search').value || '').toLowerCase();
        var cat = (bf.elements.category || {}).value || '', st = (bf.elements.status || {}).value || '';
        var hit = all.filter(function (b) {
          return (!q || (b[0] + ' ' + b[1] + ' ' + b[2]).toLowerCase().indexOf(q) >= 0) && (!cat || b[3] === cat) &&
            (!st || (st === 'sent') === !!b[5]);
        });
        var emph = list.querySelectorAll('.note-secondary .emph');
        if (emph.length >= 3) { emph[0].textContent = Math.min(50, hit.length); emph[1].textContent = hit.length; emph[2].textContent = all.length; }
        var head = list.firstElementChild;
        while (head.nextSibling) head.nextSibling.remove();
        var wrap = document.createElement('div');
        wrap.className = 'overflow-x-auto';
        wrap.innerHTML = '<table class="table"><tbody>' + hit.slice(0, 50).map(function (b) {
          return '<tr><td><div class="flex flex-col"><span class="emph">' + esc(b[0]) + '</span><span class="note">' + esc(b[2]) + '</span></div></td>' +
            '<td><span class="badge badge-neutral">' + esc(b[3]) + '</span></td>' +
            '<td><span class="text-secondary text-sm uppercase">' + esc(b[4]) + '</span></td>' +
            '<td><span class="badge ' + (b[5] ? 'badge-success' : 'badge-neutral') + '">' + (b[5] ? '✓' : '·') + '</span></td></tr>';
        }).join('') + '</tbody></table>';
        list.appendChild(wrap);
      });
    });
    bf.addEventListener('input', run);
    bf.addEventListener('change', run);
  }

  // Accounts: search every service on the client; links go to the services' own pages.
  var af = $('form[action="/accounts"] input[name=q]');
  if (af) {
    var form = af.form, services = null, results = document.createElement('div');
    results.className = 'card overflow-hidden mb-4';
    results.hidden = true;
    form.after(results);
    var others = [];
    for (var n = results.nextElementSibling; n; n = n.nextElementSibling) others.push(n);
    af.addEventListener('input', debounce(function () {
      (services ? Promise.resolve(services) : load('services')).then(function (all) {
        services = all;
        var q = af.value.trim().toLowerCase();
        results.hidden = !q;
        others.forEach(function (o) { o.hidden = !!q; });
        if (!q) return;
        var hit = all.filter(function (s) { return (s[0] + ' ' + s[1]).toLowerCase().indexOf(q) >= 0; });
        results.innerHTML = '<div class="divide-subtle divide-y">' + hit.slice(0, 30).map(function (s) {
          return '<div class="p-4"><div class="flex flex-wrap gap-2 items-center justify-between"><h3 class="emph">' + esc(s[0]) + '</h3>' +
            (s[2] ? '<a href="' + esc(s[2]) + '" target="_blank" rel="noopener noreferrer" class="btn btn-secondary text-sm">delete</a>' : '') +
            '</div><p class="mt-1 note">' + esc(s[1]) + '</p></div>';
        }).join('') + '</div><p class="note p-4">' + hit.length + ' / ' + all.length + '</p>';
      });
    }));
  }

  // Tour
  var steps = [
    { page: '', sel: 'ul.figures' },
    { page: 'brokers/', sel: '#broker-filters', wait: true },
    { page: 'pipeline/', sel: '#pipeline-content' },
    { page: 'tasks/', sel: '#items-list' },
    { page: 'accounts/', sel: 'form[action="/accounts"]', wait: true },
    { page: 'settings/', sel: '.lang-switcher', wait: true },
    { page: '', sel: '.demo-bar', last: true }
  ];
  var KEY = 'delistd-demo-tour';
  var idx = parseInt(sessionStorage.getItem(KEY) || '-1', 10);
  var spot, card, current = -1;
  var narrow = matchMedia('(max-width: 720px)');

  function stop() {
    sessionStorage.removeItem(KEY);
    if (spot) spot.remove();
    if (card) card.remove();
    spot = card = null; current = -1;
  }
  function go(i) {
    sessionStorage.setItem(KEY, i);
    if (steps[i].page !== page && !steps[i].last) { location.href = base + steps[i].page; return; }
    show(i);
  }
  function show(i) {
    var s = steps[i], el = $(s.sel);
    if (!el) { stop(); return; }
    current = i;
    if (!spot) { spot = document.createElement('div'); spot.className = 'tour-spot'; document.body.appendChild(spot); }
    if (!card) {
      card = document.createElement('div');
      card.className = 'tour-card card';
      card.setAttribute('role', 'dialog');
      card.tabIndex = -1;
      document.body.appendChild(card);
    }
    var n = i + 1;
    card.setAttribute('aria-label', T['s' + n + 't']);
    card.innerHTML = '<h3 class="font-display">' + esc(T['s' + n + 't']) + '</h3><p class="note-secondary">' + esc(T['s' + n + 'x']) + '</p>' +
      (s.wait ? '<p class="tour-hint emph">' + esc(T.hint) + '</p>' : '') +
      '<div class="tour-row"><span class="tour-count note-xs">' + n + ' / ' + steps.length + '</span><span class="tour-actions">' +
      '<button type="button" class="btn btn-ghost" data-t="skip">' + esc(T.close) + '</button>' + (i > 0 ? '<button type="button" class="btn btn-secondary" data-t="back">' + esc(T.back) + '</button>' : '') +
      '<button type="button" class="btn btn-primary" data-t="next">' + esc(s.last ? T.finish : T.next) + '</button></span></div>';
    place(el);
    // fonts and images move the layout after first paint
    setTimeout(function () { if (current === i && spot) place(el); }, 400);
    card.onclick = function (e) {
      var b = e.target.closest('button'); if (!b) return;
      e.stopPropagation();
      if (b.dataset.t === 'skip') stop();
      else if (b.dataset.t === 'back') go(i - 1);
      else if (s.last) { stop(); location.href = base; } else go(i + 1);
    };
    card.focus({ preventScroll: true });
  }
  function place(el) {
    var top = el.getBoundingClientRect().top + scrollY - (narrow.matches ? 72 : innerHeight * 0.3);
    window.scrollTo({ top: Math.max(0, top), behavior: 'instant' });
    var r = el.getBoundingClientRect(), pad = 8;
    spot.style.cssText = 'left:' + (r.left + scrollX - pad) + 'px;top:' + (r.top + scrollY - pad) + 'px;width:' + (r.width + pad * 2) + 'px;height:' + (r.height + pad * 2) + 'px';
    if (narrow.matches) { card.style.cssText = ''; return; }
    var cardTop = r.bottom + scrollY + 16;
    if (r.bottom + card.offsetHeight + 80 > innerHeight && r.top > card.offsetHeight + 40) cardTop = r.top + scrollY - card.offsetHeight - 16;
    var left = Math.max(12, Math.min(r.left + scrollX, document.documentElement.clientWidth - card.offsetWidth - 12));
    card.style.cssText = 'top:' + cardTop + 'px;left:' + left + 'px';
  }
  addEventListener('resize', function () { if (current >= 0) show(current); });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape' && card) stop(); });

  function init() {
    var bar = document.createElement('div');
    bar.className = 'demo-bar';
    bar.setAttribute('role', 'note');
    bar.innerHTML = '<span>' + esc(T.bar) + '</span><span class="demo-actions"><button type="button" class="btn btn-secondary" data-tour>' + esc(T.tour) + '</button><a class="btn btn-primary" href="/' + (lang === 'en' ? '' : lang + '/') + '">' + esc(T.get) + '</a></span>';
    document.body.appendChild(bar);
    document.documentElement.style.setProperty('--demo-bar-h', bar.offsetHeight + 'px');
    bar.addEventListener('click', function (e) {
      if (e.target.closest('[data-tour]')) { e.preventDefault(); var t = $('.demo-toast'); if (t) t.hidden = true; go(0); }
    });
    if (idx >= 0 && steps[idx] && (steps[idx].page === page || steps[idx].last)) show(idx);
    else if (idx >= 0) stop();
    if (!sessionStorage.getItem('delistd-demo-seen') && page === '' && idx < 0) {
      sessionStorage.setItem('delistd-demo-seen', '1');
      toast(T['new']);
    }
  }
  load('tour-' + lang).catch(function () { return load('tour-en'); }).then(function (t) { T = t; init(); });
})();
