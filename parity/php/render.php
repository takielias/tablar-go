<?php

// Renders each case in ../cases with the released PHP package and saves the
// HTML in ../golden. Run it through scripts/check-parity.sh or by hand:
//
//     composer install --no-scripts && php render.php

use Illuminate\Contracts\Console\Kernel;
use Illuminate\Foundation\Application;
use Illuminate\Http\Request;

require __DIR__.'/vendor/autoload.php';

$work = sys_get_temp_dir().'/tablar-parity-'.bin2hex(random_bytes(6));
foreach (['cache', 'framework/views'] as $folder) {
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

function render(string $work, array $case): string
{
    $app = Application::configure(__DIR__)->create();
    $app->useStoragePath($work);
    $app->make(Kernel::class)->bootstrap();
    $app->instance('request', Request::create($case['path'] ?? '/'));
    config($case['config'] ?? []);

    return view($case['view'], $case['data'] ?? [])->render();
}

$golden = dirname(__DIR__).'/golden';
array_map(unlink(...), glob("$golden/*.html"));

foreach (glob(dirname(__DIR__).'/cases/*.json') as $file) {
    $case = json_decode(file_get_contents($file), true, 512, JSON_THROW_ON_ERROR);
    $name = basename($file, '.json');
    file_put_contents("$golden/$name.html", trim(render($work, $case))."\n");
    echo "$name\n";
}
