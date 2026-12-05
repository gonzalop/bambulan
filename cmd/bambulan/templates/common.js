function openDialog(el) {
    if (el && !el.open) el.showModal();
}

function closeDialog(el) {
    if (el && el.open) el.close();
}

// Prevent Esc dismissal on non-dismissible progress dialogs (e.g. Safari lacking closedby="none")
for (const el of document.querySelectorAll('dialog[closedby="none"]')) {
    el.addEventListener('cancel', (e) => e.preventDefault());
}

// Light-dismiss fallback for browsers without native dialog closedby="any" (Safari)
if (!('closedBy' in HTMLDialogElement.prototype)) {
    const outside = (e, dialog) => {
        const r = dialog.getBoundingClientRect();
        return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    for (const dialog of document.querySelectorAll('dialog[closedby="any"]')) {
        let pressedOutside = false;
        dialog.addEventListener('pointerdown', (e) => { pressedOutside = outside(e, dialog); });
        dialog.addEventListener('pointerup', (e) => { if (pressedOutside && outside(e, dialog)) dialog.close(); });
    }
}

const colorSchemeMeta = document.querySelector('meta[name="color-scheme"]');
const darkMedia = window.matchMedia('(prefers-color-scheme: dark)');

function getSystemTheme() {
    return darkMedia.matches ? 'dark' : 'light';
}

function getEffectiveTheme() {
    const content = colorSchemeMeta ? colorSchemeMeta.content : 'light dark';
    if (content === 'light' || content === 'dark') return content;
    return getSystemTheme();
}

function toggleTheme() {
    const target = getEffectiveTheme() === 'light' ? 'dark' : 'light';
    const system = getSystemTheme();
    try {
        if (target === system) {
            localStorage.removeItem('bambulan_theme');
        } else {
            localStorage.setItem('bambulan_theme', target);
        }
    } catch (e) {}
    if (colorSchemeMeta) {
        colorSchemeMeta.content = target === system ? 'light dark' : target;
    }
    updateThemeIcon();
}

function updateThemeIcon() {
    const effective = getEffectiveTheme();
    const btn = document.getElementById('btnThemeToggle');
    if (btn) {
        btn.textContent = effective === 'light' ? '🌙' : '☀️';
        const label = effective === 'light' ? 'Switch to dark theme' : 'Switch to light theme';
        btn.setAttribute('aria-label', label);
        btn.title = label;
    }
}

darkMedia.addEventListener('change', updateThemeIcon);
window.addEventListener('storage', (e) => {
    if (e.key === 'bambulan_theme' && colorSchemeMeta) {
        colorSchemeMeta.content = (e.newValue === 'light' || e.newValue === 'dark') ? e.newValue : 'light dark';
        updateThemeIcon();
    }
});
updateThemeIcon();
