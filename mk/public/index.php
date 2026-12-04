<?php

declare(strict_types=1);

use Phalcon\Di\FactoryDefault;
use Phalcon\Mvc\Application;
use Phalcon\Support\Debug;

$requestUri = (string) filter_input(INPUT_GET, '_url');

if (preg_match('#^/api/v\d/(buyer|merchant)/[a-z\d]{32}#', $requestUri)) {
	$curl = curl_init();
	curl_setopt_array($curl, [
		CURLOPT_URL     => 'http://laukpauk.id:3001' . $requestUri,
		CURLOPT_HEADER  => 0,
		CURLOPT_TIMEOUT => 30,
	]);
	$customHeader  = ['X-Requested-With: ' . filter_input(INPUT_SERVER, 'HTTP_X_REQUESTED_WITH')];
	$authorization = filter_input(INPUT_SERVER, 'Authorization');
	$userData      = filter_input(INPUT_SERVER, 'HTTP_USER_DATA');
	if ($authorization) {
		$customHeader[] = 'Authorization: ' . $authorization;
	}
	if ($userData) {
		$customHeader[] = 'User-Data: ' . $userData;
	}
	$method = filter_input(INPUT_SERVER, 'REQUEST_METHOD');
	if ($method === 'POST') {
		$customHeader[] = 'Content-Type: ' . filter_input(INPUT_SERVER, 'CONTENT_TYPE');
	}
	// CURLOPT_* keys are integers, so merge with + (spreading would renumber them).
	curl_setopt_array($curl, [CURLOPT_HTTPHEADER => $customHeader] + match ($method) {
		'POST'    => [
			CURLOPT_POST       => 1,
			CURLOPT_POSTFIELDS => json_encode(json_decode(file_get_contents('php://input'))),
		],
		'OPTIONS' => [CURLOPT_CUSTOMREQUEST => 'OPTIONS'],
		default   => [],
	});
	curl_exec($curl);
	exit;
}

define('APP_PATH', realpath('..') . '/');

/**
 * Enable framework debugger
 */
new Debug()->listen();

/**
 * The FactoryDefault Dependency Injector automatically register the right services providing a full stack framework
 */
$di = new FactoryDefault;

/**
 * Read the configuration
 */
$config = require APP_PATH . 'apps/config/config.php';

/**
 * Read the services
 */
require APP_PATH . 'apps/config/services.php';

// Specify routes for modules
// More information how to set the router up https://docs.phalcon.io/5.0/en/routing
require APP_PATH . 'apps/config/routes.php';

try {
	// Create an application
	$application = new Application($di);

	// Register the installed modules
	$application->registerModules([
		'frontend' => [
			'className' => \Application\Frontend\Module::class,
			'path'      => APP_PATH . 'apps/frontend/Module.php',
		],
		'v3' => [
			'className' => \Application\Api\V3\Module::class,
			'path'      => APP_PATH . 'apps/api/v3/Module.php',
		],
		'backend' => [
			'className' => \Application\Backend\Module::class,
			'path'      => APP_PATH . 'apps/backend/Module.php',
		],
	]);

	// Handle the request. Phalcon 5 no longer reads the _url parameter by itself,
	// so pass the rewritten URI (see public/.htaccess) explicitly.
	$response = $application->handle($requestUri !== '' ? $requestUri : '/');

	$response->send();
} catch (Exception $e) {
	echo $e->getMessage() . ' @file: ' . $e->getFile() . ', line: ' . $e->getLine();
}
