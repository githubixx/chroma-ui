// SPDX-License-Identifier: GPL-3.0-or-later
// Theme bootstrap extracted from vdradmin-go; selection remains server-owned.
(() => {
    const normalize = value => (value || '').toLowerCase() || 'system';
    const root = document.documentElement;
    if (normalize(root.dataset.theme) === 'system') {
        const fallback = normalize(root.dataset.themeDefault);
        if (fallback !== 'system') {
            root.dataset.theme = fallback;
        } else {
            delete root.dataset.theme;
        }
    }
    // Wall-clock animation phase so CSS background loops continue seamlessly across page loads without storage.
    root.style.setProperty('--chroma-anim-clock', `-${((Date.now() / 1000) % 86400).toFixed(3)}s`);

    if (root.dataset.theme === 'hacker-1') {
        const offset = (min, max, unit) => `${min + Math.random() * (max - min)}${unit}`;
        const placeTerminal = side => {
            root.style.setProperty(`--hacker-${side}-x`, offset(1.5, 4, 'vw'));
            root.style.setProperty(`--hacker-${side}-y`, side === 'left' ? offset(14, 32, 'vh') : offset(12, 29, 'vh'));
        };
        placeTerminal('left');
        placeTerminal('right');
        root.addEventListener('animationiteration', event => {
            if (event.target !== document.body || event.animationName !== 'hacker-terminal-stream') return;
            if (event.pseudoElement === '::before') placeTerminal('left');
            if (event.pseudoElement === '::after') placeTerminal('right');
        });
    }

    // Keep viewport custom properties in sync so GPU-composited @keyframes recalculate after window resizes.
    const syncViewport = () => {
        root.style.setProperty('--chroma-vw', `${window.innerWidth}px`);
        root.style.setProperty('--chroma-vh', `${window.innerHeight}px`);
    };
    syncViewport();
    const resizeKey = Symbol.for('chroma.viewportSync');
    if (!window[resizeKey]) {
        let resizeFrame = 0;
        const onResize = () => {
            if (resizeFrame) return;
            resizeFrame = requestAnimationFrame(() => {
                resizeFrame = 0;
                syncViewport();
            });
        };
        window[resizeKey] = onResize;
        window.addEventListener('resize', onResize, { passive: true });
    }
})();
