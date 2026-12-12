// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

(() => {
    const sel = document.getElementById('mail_provider');
    const set = (id, v) => { const el = document.getElementById(id); if (el) el.value = v || ''; };
    sel.addEventListener('change', () => {
        const o = sel.selectedOptions[0].dataset;
        set('smtp_host', o.smtpHost); set('smtp_port', o.smtpPort);
        set('imap_host', o.imapHost); set('imap_port', o.imapPort);
        document.getElementById('mail_provider_note').textContent = o.note;
        const oauth = o.oauth === '1';
        document.getElementById('oauth_block').hidden = !oauth;
        document.getElementById('password_block').hidden = oauth;
        const help = document.getElementById('mail_provider_help');
        help.href = o.help; help.hidden = !o.help;
        if (sel.value === 'custom' || sel.value === 'ses') document.getElementById('mail_server').open = true;
    });
    const addr = document.getElementById('mail_address'), saved = document.getElementById('oauth_signed_in');
    if (addr && saved) {
        const same = () => addr.value.trim().toLowerCase() === saved.dataset.address.trim().toLowerCase();
        addr.addEventListener('input', () => {
            saved.hidden = !same();
            document.getElementById('oauth_other_address').hidden = same();
        });
    }
    document.getElementById('mail_provider_help').hidden = !document.getElementById('mail_provider_help').getAttribute('href');
})();
