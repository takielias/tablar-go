// At the right edge of the screen, a menu in the bar at the top opens to the left.
document.addEventListener('shown.bs.dropdown', ({ target }) => {
    const menu = target.nextElementSibling;
    if (!menu || !target.closest('#navbar-menu')) {
        return;
    }
    menu.classList.remove('opens-left');
    menu.classList.toggle('opens-left', menu.getBoundingClientRect().right > document.documentElement.clientWidth);
});
