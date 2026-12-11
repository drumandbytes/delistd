(function () {
  'use strict';
  var root = '/try/';
  var langs = {};
  document.querySelectorAll('select[name=lang] option').forEach(function (o) { langs[o.value] = 1; });
  var m = location.pathname.slice(root.length).split('/');
  var lang = langs[m[0]] ? m.shift() : 'en';
  var page = m.join('/');
  var base = root + (lang === 'en' ? '' : lang + '/');

  function $(s, r) { return (r || document).querySelector(s); }
  function esc(s) { return String(s).replace(/[&<>"']/g, function (c) { return '&#' + c.charCodeAt(0) + ';'; }); }

  var timer;
  function toast(msg) {
    var t = $('.demo-toast');
    if (!t) { t = document.createElement('div'); t.className = 'demo-toast'; t.setAttribute('role', 'status'); document.body.appendChild(t); }
    t.textContent = msg || 'This is a demo: it only shows the screens. Install Delistd to use it.';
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
    var el = e.target.closest('[hx-post],[hx-delete],[hx-get],[data-demo-off],button[type=submit]');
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
            '<td><span class="badge ' + (b[5] ? 'badge-success' : 'badge-neutral') + '">' + (b[5] ? 'Sent' : 'Pending') + '</span></td></tr>';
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
        }).join('') + '</div><p class="note p-4">' + hit.length + ' of ' + all.length + '</p>';
      });
    }));
  }

  // Tour
  var steps = [
    { page: '', sel: 'ul.figures', title: 'Your overview', text: 'The dashboard shows how many brokers Delistd knows (1,354 here), how many requests went out and how many are still pending. This account is fictional.' },
    { page: 'brokers/', sel: '#broker-filters', title: 'The whole broker list', text: 'Every broker is searchable by name, email or category. Type a name such as "spo" in the search box.', wait: { sel: '#broker-search', ev: 'input' } },
    { page: 'pipeline/', sel: '#pipeline-content', title: 'Replies, sorted for you', text: 'Delistd reads the replies, sorts them into confirmed, rejected, needs a form or needs your confirmation, and flags the ones that need a person.' },
    { page: 'tasks/', sel: '#items-list', title: 'What needs you', text: 'Forms to fill in, links to confirm and replies to review wait here. Delistd never clicks or submits anything without you.' },
    { page: 'accounts/', sel: 'form[action="/accounts"]', title: 'Account deletion checklist', text: 'A checklist of 1,589 services with a link to each one\'s own deletion page. Search "face" to try it. Nothing is sent by email.', wait: { sel: 'input[name=q]', ev: 'input' } },
    { page: 'settings/', sel: '.lang-switcher', title: 'Your language', text: 'The interface comes in 35 languages. Pick one here to see this demo in it.', wait: { sel: '.lang-switcher select', ev: 'change' } },
    { page: '', sel: '.demo-bar', title: 'That is the tour', text: 'Delistd runs on your computer, sends the requests from your own mailbox and has no telemetry. It is free and open source.', last: true }
  ];
  var KEY = 'delistd-demo-tour';
  var idx = parseInt(sessionStorage.getItem(KEY) || '-1', 10);
  var spot, card;

  function stop() { sessionStorage.removeItem(KEY); if (spot) spot.remove(); if (card) card.remove(); spot = card = null; }
  function go(i) {
    var s = steps[i];
    sessionStorage.setItem(KEY, i);
    if (s.page !== page && i !== steps.length - 1) { location.href = base + s.page; return; }
    show(i);
  }
  function show(i) {
    var s = steps[i], el = $(s.sel);
    if (!el) { stop(); return; }
    if (!spot) { spot = document.createElement('div'); spot.className = 'tour-spot'; document.body.appendChild(spot); }
    if (!card) { card = document.createElement('div'); card.className = 'tour-card'; card.setAttribute('role', 'dialog'); document.body.appendChild(card); }
    el.scrollIntoView({ block: 'center' });
    var r = el.getBoundingClientRect(), sx = scrollX, sy = scrollY, pad = 6;
    spot.style.cssText = 'left:' + (r.left + sx - pad) + 'px;top:' + (r.top + sy - pad) + 'px;width:' + (r.width + pad * 2) + 'px;height:' + (r.height + pad * 2) + 'px';
    card.innerHTML = '<h3>' + esc(s.title) + '</h3><p>' + esc(s.text) + '</p>' +
      (s.wait ? '<p class="tour-hint">Try it, then press Next.</p>' : '') +
      '<div class="tour-row"><span class="tour-count">' + (i + 1) + ' / ' + steps.length + '</span><span>' +
      '<button data-t="skip">Close</button> ' + (i > 0 ? '<button data-t="back">Back</button> ' : '') +
      '<button class="primary" data-t="next">' + (s.last ? 'Finish' : 'Next') + '</button></span></div>';
    var top = r.bottom + sy + 14, left = Math.max(12, Math.min(r.left + sx, document.documentElement.clientWidth - card.offsetWidth - 12));
    if (r.bottom + card.offsetHeight + 80 > innerHeight && r.top > card.offsetHeight + 40) top = r.top + sy - card.offsetHeight - 14;
    card.style.cssText = 'top:' + top + 'px;left:' + left + 'px';
    card.onclick = function (e) {
      var b = e.target.closest('button'); if (!b) return;
      e.stopPropagation();
      if (b.dataset.t === 'skip') stop();
      else if (b.dataset.t === 'back') go(i - 1);
      else if (s.last) { stop(); location.href = base; } else go(i + 1);
    };
  }
  function start() { var t = $('.demo-toast'); if (t) t.hidden = true; go(0); }

  var bar = document.createElement('div');
  bar.className = 'demo-bar';
  bar.setAttribute('role', 'note');
  bar.innerHTML = 'Demo with fictional data. Nothing here is sent or saved. <button type="button" data-tour>Take the tour</button> <a href="/">Get Delistd</a>';
  document.body.appendChild(bar);
  bar.addEventListener('click', function (e) { if (e.target.closest('[data-tour]')) { e.preventDefault(); start(); } });
  if (idx >= 0 && steps[idx] && steps[idx].page === page) show(idx);
  else if (idx >= 0 && steps[idx] && idx === steps.length - 1) show(idx);
  else if (idx >= 0) stop();
  if (!sessionStorage.getItem('delistd-demo-seen') && page === '' && idx < 0) {
    sessionStorage.setItem('delistd-demo-seen', '1');
    toast('New here? Press "Take the tour" below.');
  }
})();
