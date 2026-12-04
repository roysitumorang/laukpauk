<?php

use Phalcon\Config\Config;

return new Config([
	'application' => [
		'modelsDir'  => APP_PATH . 'apps/models/',
		'pluginsDir' => APP_PATH . 'apps/plugins/',
		'libraryDir' => APP_PATH . 'apps/library/',
		'baseUri'    => '/',
	],
	'database' => [
		'adapter'    => 'postgresql',
		'host'       => 'localhost',
		'username'   => 'postgres',
		'password'   => 'tR1adpass#',
		'dbname'     => 'laukpauk_marketplace',
		'persistent' => true,
		'options'    => [
			PDO::ATTR_EMULATE_PREPARES => false,
			PDO::ATTR_ERRMODE          => PDO::ERRMODE_EXCEPTION,
		],
	],
	'timezone' => 'Asia/Jakarta',
	'perPage'  => 10,
	'upload'   => [
		'maxSize' => '2M',
		'path'    => APP_PATH . 'public/assets/image/'
	],
	'encryptionKey' => 'wWw.L@4ukPauK.1d',
	'pushApiKey'    => 'AAAAjN8YD00:APA91bGhZXW6-8NOsWTG0lPKSaVGpksJrpOJ2ojfsSgPDg4fexpGWaukR0BObnw3ffgy-hFyVsNtNiUcP3D6Tpxo-nayraro7eqHiFy1HHQxsACbDWYt9b844Oief8NGYwEgNEwGj_SB_B7aLyNRhC6GX5fJm16UDg',
	'onesignal'     => [
		'appId'  => '4d5abdc5-c536-4832-a67a-fb247d99c669',
		'apiKey' => 'NWFiNWZlNjgtNWFjYi00OGE2LTljOTYtNWVkYjRkZGYyNWVm',
	],
	'sms' => [
		'sendEndpoint'    => 'https://reguler.zenziva.net/apps/smsapi.php',
		'balanceEndpoint' => 'https://reguler.zenziva.net/apps/smsapibalance.php',
		'username'        => '3cg4o9',
		'password'        => 'l4ukp@uk',
	],
]);
