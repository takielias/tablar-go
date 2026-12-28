// Bootstrap gives the focus to the button of a menu that it closes, also when the
// visitor has just moved on to something else with Tab or a click. That takes
// them back. So put the focus where they moved it.
let chosen;

function remember(event) {
    chosen = event.type === 'click' || event.key === 'Tab' ? document.activeElement : null;
}

function restore() {
    const taken = document.activeElement?.matches('[data-bs-toggle="dropdown"]');
    if (taken && chosen && chosen !== document.body && chosen !== document.activeElement && chosen.checkVisibility()) {
        chosen.focus({ preventScroll: true });
    }
}

// Bootstrap listens on the document, between these two.
for (const type of ['keyup', 'click']) {
    window.addEventListener(type, remember, true);
    window.addEventListener(type, restore);
}
