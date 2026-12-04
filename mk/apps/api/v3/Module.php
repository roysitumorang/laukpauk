<?php

namespace Application\Api\V3;

use Application\Models\Role;
use Application\Models\User;
use IntlDateFormatter;
use Phalcon\Autoload\Loader;
use Phalcon\Cache\Adapter\Redis;
use Phalcon\Cache\Cache;
use Phalcon\Di\DiInterface;
use Phalcon\Events\Event;
use Phalcon\Events\Manager as EventsManager;
use Phalcon\Http\Response;
use Phalcon\Mvc\Dispatcher;
use Phalcon\Mvc\Dispatcher\Exception as DispatchException;
use Phalcon\Mvc\ModuleDefinitionInterface;
use Phalcon\Mvc\View;
use Phalcon\Storage\SerializerFactory;

class Module implements ModuleDefinitionInterface {
	/**
	 * Register a specific autoloader for the module.
	 */
	#[\Override]
	function registerAutoloaders(?DiInterface $di = null): void {
		$application = $di->getConfig()->application;
		new Loader()->setNamespaces([
			'Application\Api\V3\Buyer'    => APP_PATH . 'apps/api/v3/buyer/',
			'Application\Api\V3\Merchant' => APP_PATH . 'apps/api/v3/merchant/',
			'Application\Models'          => $application->modelsDir,
			'Application\Plugins'         => $application->pluginsDir,
			'Application\Library'         => $application->libraryDir,
		])->register();
	}

	/**
	 * Register specific services for the module.
	 */
	#[\Override]
	function registerServices(DiInterface $di): void {
		// Registering a dispatcher
		$di->set('dispatcher', function() {
			$dispatcher    = new Dispatcher;
			$eventsManager = new EventsManager;
			$dispatcher->setDefaultNamespace('Application\Api\V3\Controllers');
			$eventsManager->attach('dispatch:beforeDispatchLoop', function(Event $event, $dispatcher) {
				$oldParams = $dispatcher->getParams();
				$newParams = [];
				foreach ($oldParams as $key => $value) {
					if (!is_string($value) || !str_contains($value, ':')) {
						$newParams[$key] = $value;
						continue;
					}
					[$newKey, $newValue] = explode(':', $value);
					$newParams[$newKey]      = $newValue;
				}
				$dispatcher->setParams($newParams);
			});
			$eventsManager->attach('dispatch:beforeException', function(Event $event, $dispatcher, $exception) {
				if ($exception instanceof DispatchException && in_array($exception->getCode(), [DispatchException::EXCEPTION_HANDLER_NOT_FOUND, DispatchException::EXCEPTION_ACTION_NOT_FOUND])) {
					$dispatcher->forward([
						'controller' => 'errors',
						'action'     => 'notFound',
					]);
				} else {
					$dispatcher->forward([
						'controller' => 'errors',
						'action'     => 'uncaughtException',
					]);
				}
				return false;
			});
			$dispatcher->setEventsManager($eventsManager);
			return $dispatcher;
		});

		// Registering the view component
		$di->set('view', function() {
			$view = new View;
			$view->disable();
			return $view;
		});

		// Registering the response component
		$di->set('response', function() {
			$response = new Response;
			$response->setStatusCode(200, 'OK');
			$response->setContentType('application/json', 'UTF-8');
			$response->setHeader('Access-Control-Allow-Origin', '*');
			$response->setHeader('Access-Control-Allow-Methods', 'POST, GET, OPTIONS');
			$response->setHeader('Access-Control-Allow-Headers', 'Origin, X-Requested-With, Content-Range, Content-Disposition, Content-Type, Authorization, User-Data, App-Version');
			$response->setHeader('Access-Control-Allow-Credentials', 'true');
			return $response;
		});

		// Register the cache component
		$di->set('cache', fn() => new Cache(new Redis(new SerializerFactory(), [
			'host'       => 'localhost',
			'port'       => 6379,
			'persistent' => true,
			'index'      => 0,
			'lifetime'   => 172800,
		])));

		$di->set('session', fn() => null);

		$di->set('currentUser', function() {
			$accessToken = strtr((string) filter_input(INPUT_SERVER, 'Authorization'), ['Bearer ' => '']);
			if (!$accessToken) {
				return null;
			}
			$payload = $this->getJsonWebToken()->decode($accessToken);
			return User::findFirst(['status = 1 AND apiKey = ?0 AND (roleId = ?1 OR roleId = ?2)', 'bind' => [$payload->api_key, Role::MERCHANT, Role::BUYER]]);
		});

		$di->set('post', fn() => $this->getRequest()->getJsonRawBody());

		$di->set('server', fn() => json_decode($this->getRequest()->getServer('HTTP_USER_DATA') ?? ''));

		$di->set('dateFormatter', fn() => new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->getCurrentDatetime()->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'd MMM yyyy'
		));

		$di->set('dayFormatter', fn() => new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->getCurrentDatetime()->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'EEEE'
		));
	}
}
