import '@tabler/core/dist/css/tabler.css';
import '@tabler/icons-webfont/dist/tabler-icons.css';
import './tablar.css';
import './keep-focus.js';
import './open-left.js';
import './show-password.js';
import { bootstrap } from '@tabler/core/dist/js/tabler.esm.js';

// Other packages use this copy. A second one would handle every click twice,
// so dropdowns would open and close at once.
window.bootstrap = bootstrap;
