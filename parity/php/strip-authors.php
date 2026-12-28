<?php

// Composer copies the authors of every package, with their email addresses,
// into composer.lock. Installing doesn't need them, so don't publish them.

$file = __DIR__.'/composer.lock';
$lock = json_decode(file_get_contents($file), false, 512, JSON_THROW_ON_ERROR);

foreach ([...$lock->packages, ...$lock->{'packages-dev'}] as $package) {
    unset($package->authors, $package->support, $package->funding);
}

$json = json_encode($lock, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR);
file_put_contents($file, $json."\n");
