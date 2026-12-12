// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

(() => {
    const dob = document.getElementById('date_of_birth');
    if (!dob) return;
    dob.max = new Date().toISOString().slice(0, 10);
    // A date that doesn't exist (31.11.2000) reads as "" to the form, so it
    // would be dropped silently: flag it instead.
    const check = () => dob.setCustomValidity(dob.validity.badInput ? t("That date doesn't exist (check the day against the month)") : '');
    dob.addEventListener('input', check);
    dob.addEventListener('change', check);
})();
