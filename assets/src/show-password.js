// The button in a password field shows what was typed.
for (const button of document.querySelectorAll('[data-show-password]')) {
    const input = document.getElementById(button.dataset.showPassword);
    const icon = button.querySelector('i');
    const show = (shown) => {
        input.type = shown ? 'text' : 'password';
        button.setAttribute('aria-pressed', shown);
        icon.classList.toggle('ti-eye', !shown);
        icon.classList.toggle('ti-eye-off', shown);
    };
    button.hidden = false;
    button.addEventListener('click', () => show(input.type === 'password'));

    // A browser may remember what was typed in an ordinary text field.
    input.form?.addEventListener('submit', () => show(false));
}
