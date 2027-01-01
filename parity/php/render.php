<?php

// Renders each case in ../cases with the released PHP package and saves the
// HTML in ../golden. Run it through scripts/check-parity.sh or by hand:
//
//     composer install --no-scripts && php render.php

use Illuminate\Auth\GenericUser;
use Illuminate\Contracts\Auth\Access\Gate;
use Illuminate\Contracts\Console\Kernel;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Vite;
use Illuminate\Http\Request;
use Illuminate\Pagination\LengthAwarePaginator;
use Illuminate\Pagination\Paginator;
use Illuminate\Support\HtmlString;
use Illuminate\Support\MessageBag;
use Illuminate\Support\ViewErrorBag;

require __DIR__.'/vendor/autoload.php';

$work = sys_get_temp_dir().'/tablar-parity-'.bin2hex(random_bytes(6));
foreach (['cache', 'framework/views', 'pages'] as $folder) {
    mkdir("$work/$folder", 0700, true);
}
register_shutdown_function(fn () => (new Illuminate\Filesystem\Filesystem)->deleteDirectory($work));

// Fixed values, so that the result is the same on every computer.
foreach ([
    'APP_ENV' => 'testing',
    'APP_KEY' => 'base64:'.base64_encode(str_repeat('0', 32)),
    'APP_URL' => 'http://example.com',
    'CACHE_STORE' => 'array',
    'SESSION_DRIVER' => 'array',
    'APP_PACKAGES_CACHE' => "$work/cache/packages.php",
    'APP_SERVICES_CACHE' => "$work/cache/services.php",
] as $name => $value) {
    putenv("$name=$value");
    $_ENV[$name] = $_SERVER[$name] = $value;
}

// Stands in for the app's own Vite build, which these cases don't have.
class NoVite extends Vite
{
    public function __invoke($entrypoints, $buildDirectory = null): HtmlString
    {
        return new HtmlString('');
    }
}

/**
 * A case names a "view", or gives the source of a page in "blade". It may also set:
 *
 *   config   values of config()
 *   locale   the language of the page
 *   user     attributes of the signed-in user
 *   session  values in the session, such as a flash message
 *   errors   validation messages
 *   data     other variables of the view
 *   pages    {"total", "perPage", "page", "simple"} of a $paginator
 *   path     the path of the page, instead of "/page"
 *   routes   the path of each named route
 *   can      the roles that have each ability
 *   visits   values of the above for each visit. The file then holds them all
 */
function render(string $work, string $name, array $case): string
{
    $app = Application::configure(__DIR__)->withExceptions()->create();
    $app->useStoragePath($work);
    $app->make(Kernel::class)->bootstrap();
    $app->instance('request', $request = Request::create('http://example.com'.($case['path'] ?? '/page')));
    $app->instance(Vite::class, new NoVite);
    config($case['config'] ?? []);
    $app->setLocale($case['locale'] ?? 'en');

    $session = $app->make('session')->driver();
    $session->put(['_token' => 'token'] + ($case['session'] ?? []));
    $request->setLaravelSession($session);
    foreach ($case['routes'] ?? [] as $route => $path) {
        $app->make('router')->get($path, ['as' => $route, fn () => '']);
    }
    foreach ($case['can'] ?? [] as $ability => $roles) {
        $app->make(Gate::class)->define($ability, fn ($user) => in_array($user->role, $roles));
    }
    if (isset($case['user'])) {
        $app->make('auth')->guard()->setUser(new GenericUser(['id' => 1] + $case['user']));
    }

    $data = ['errors' => (new ViewErrorBag)->put('default', new MessageBag($case['errors'] ?? []))] + ($case['data'] ?? []);
    if ($pages = $case['pages'] ?? null) {
        ['total' => $total, 'perPage' => $size, 'page' => $page] = $pages;
        $options = ['path' => 'http://example.com/page'];
        $items = range(($page - 1) * $size + 1, min($total, $page * $size));
        $data['paginator'] = ($pages['simple'] ?? false)
            ? new Paginator($page * $size < $total ? [...$items, 0] : $items, $size, $page, $options)
            : new LengthAwarePaginator($items, $total, $size, $page, $options);
        $data['elements'] = ($pages['simple'] ?? false) ? [] : (fn () => $this->elements())->call($data['paginator']);
    }

    if (isset($case['blade'])) {
        $app->make('view')->addLocation("$work/pages");
        file_put_contents("$work/pages/$name.blade.php", $case['blade']);
    }

    return view($case['view'] ?? $name, $data)->render();
}

$golden = dirname(__DIR__).'/golden';
array_map(unlink(...), glob("$golden/*.html"));

foreach (glob(dirname(__DIR__).'/cases/*.json') as $file) {
    $case = json_decode(file_get_contents($file), true, 512, JSON_THROW_ON_ERROR);
    $name = basename($file, '.json');
    if (isset($case['visits'])) {
        $html = '';
        foreach ($case['visits'] as $visit => $values) {
            $html .= "<section title=\"$visit\">\n".trim(render($work, $name, $values + $case))."\n</section>\n";
        }
        $html = preg_replace('/\n\s*\n/', "\n", $html);
    } else {
        $html = render($work, $name, $case);
    }
    $html = str_replace("\r\n", "\n", trim($html));
    // The drawing on the error page has no clear licence, so don't save it.
    $html = preg_replace('~(<svg class="img"[^>]*>).*?(</svg>)~s', '$1$2', $html);
    file_put_contents("$golden/$name.html", "$html\n");
    echo "$name\n";
}
