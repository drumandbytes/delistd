// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Draws the remote page and passes mouse, keyboard and files to it. The server
// holds a frame request until the page changes, so this loop idles with the page.
(function () {
    'use strict';
    if (document.getElementById('handoff-empty')) setTimeout(() => location.reload(), 5000);
    const box = document.getElementById('handoff');
    if (!box) return;
    const base = '/handoff/' + box.dataset.id;
    const call = (path, init = {}) => fetch(base + path, { ...init, headers: { ...init.headers, 'X-Handoff': '1' } });
    const canvas = box.querySelector('canvas');
    // A see-through text field over the picture: phones only open their keyboard,
    // and input methods only compose, in one of those.
    const field = box.querySelector('textarea');
    const paint = canvas.getContext('2d');
    const fileForm = document.getElementById('handoff-file');
    const fileInput = document.getElementById('handoff-file-input');
    const fileError = document.getElementById('handoff-file-error');
    let ended = false;

    function end() {
        ended = true;
        box.hidden = fileForm.hidden = true;
        document.getElementById('handoff-ended').hidden = false;
    }

    async function watch() {
        let seen = 0;
        while (!ended) {
            const res = await call('/frame?after=' + seen + (fileForm.hidden ? '' : '&file=1'));
            if (!res.ok) return end();
            fileForm.hidden = !res.headers.has('X-Wants-File');
            if (res.status === 204) continue;
            seen = Number(res.headers.get('X-Frame'));
            const img = await createImageBitmap(await res.blob());
            if (canvas.width !== img.width || canvas.height !== img.height) {
                canvas.width = img.width;
                canvas.height = img.height;
            }
            paint.drawImage(img, 0, 0);
            img.close();
        }
    }
    watch().catch(end);

    // One request at a time keeps the order; moves that pile up collapse into the last.
    const queue = [];
    let sending = false;
    async function send(event) {
        const last = queue[queue.length - 1];
        if (event.type === 'move' && last && last.type === 'move') queue[queue.length - 1] = event;
        else queue.push(event);
        if (sending) return;
        sending = true;
        while (queue.length && !ended) {
            const body = JSON.stringify(queue.shift());
            const res = await call('/input', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body }).catch(() => null);
            if (!res || res.status === 410) end();
        }
        sending = false;
    }

    function at(e, type) {
        const r = canvas.getBoundingClientRect();
        const part = (v) => Math.min(1, Math.max(0, v));
        return { type, x: part((e.clientX - r.left) / r.width), y: part((e.clientY - r.top) / r.height), pressed: (e.buttons & 1) === 1 };
    }

    // The field always holds one character, so that Backspace on a phone, which
    // reports only what it deleted, has something to delete.
    const filler = '\u200b';
    let composing = false;
    let composed = '';
    function reset() {
        field.value = filler;
        field.setSelectionRange(1, 1);
    }
    function flush() {
        if (composed) send({ type: 'text', text: composed });
        composing = false;
        composed = '';
    }

    field.addEventListener('pointermove', (e) => send(at(e, 'move')));
    field.addEventListener('pointerdown', (e) => {
        if (e.button !== 0) return;
        if (composing) flush(); // before the click moves the page's focus
        field.setPointerCapture(e.pointerId); // a slider drag may leave the picture
        send(at(e, 'down'));
    });
    field.addEventListener('pointerup', (e) => { if (e.button === 0) send(at(e, 'up')); });
    field.addEventListener('wheel', (e) => {
        e.preventDefault();
        send({ ...at(e, 'wheel'), dx: e.deltaX, dy: e.deltaY });
    }, { passive: false });
    field.addEventListener('focus', reset);

    field.addEventListener('keydown', (e) => {
        if (e.isComposing || e.keyCode === 229) return; // an input method has it; see below
        if (e.key === 'Escape') return field.blur();
        // Ctrl+Alt is AltGr on Windows, which types characters
        if ((e.ctrlKey && !e.altKey) || e.metaKey) return; // paste arrives as its own event
        const named = /^(Backspace|Tab|Enter|Delete|Arrow(Left|Right|Up|Down)|Home|End|Page(Up|Down))$/.test(e.key);
        if (!named && [...e.key].length !== 1) return;
        e.preventDefault();
        send({ type: 'key', key: e.key });
    });
    field.addEventListener('compositionstart', () => { composing = true; composed = ''; });
    field.addEventListener('compositionupdate', (e) => { if (composing) composed = e.data; });
    field.addEventListener('compositionend', (e) => {
        if (composing) composed = e.data;
        flush();
        reset();
    });
    field.addEventListener('input', (e) => {
        if (e.isComposing || composing) return;
        if (e.inputType === 'deleteContentBackward') send({ type: 'key', key: 'Backspace' });
        else if (e.inputType === 'insertLineBreak') send({ type: 'key', key: 'Enter' });
        else if (e.data && e.inputType !== 'insertCompositionText' && e.inputType !== 'insertFromComposition') send({ type: 'text', text: e.data });
        reset();
    });
    field.addEventListener('paste', (e) => {
        e.preventDefault();
        send({ type: 'text', text: e.clipboardData.getData('text') });
    });

    fileForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const file = fileInput.files[0];
        const button = fileForm.querySelector('button');
        button.disabled = true;
        const res = await call('/file', {
            method: 'POST',
            headers: { 'Content-Type': file.type || 'application/octet-stream', 'X-File-Name': encodeURIComponent(file.name) },
            body: file,
        }).catch(() => null);
        button.disabled = false;
        fileError.hidden = Boolean(res && res.ok);
        if (res && res.ok) {
            fileForm.reset();
            fileForm.hidden = true;
        }
    });
})();
