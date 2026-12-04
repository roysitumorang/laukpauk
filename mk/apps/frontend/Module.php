<?php

namespace Application\Frontend;

use Application\Library\Session\Adapter\Database;
use Application\Models\User;
use DateTimeImmutable;
use DateTimeZone;
use Phalcon\Autoload\Loader;
use Phalcon\Di\DiInterface;
use Phalcon\Events\Event;
use Phalcon\Events\Manager as EventsManager;
use Phalcon\Mvc\Dispatcher;
use Phalcon\Mvc\Dispatcher\Exception as DispatchException;
use Phalcon\Mvc\ModuleDefinitionInterface;
use Phalcon\Mvc\View;
use Phalcon\Mvc\View\Engine\Volt;
use Phalcon\Session\Manager as SessionManager;

class Module implements ModuleDefinitionInterface {
	/**
	 * Register a specific autoloader for the module.
	 */
	#[\Override]
	function registerAutoloaders(?DiInterface $di = null): void {
		$application = $di->getConfig()->application;
		new Loader()->setNamespaces([
			'Application\Frontend\Controllers' => APP_PATH . 'apps/frontend/controllers/',
			'Application\Frontend\Forms'       => APP_PATH . 'apps/frontend/forms',
			'Application\Models'               => $application->modelsDir,
			'Application\Plugins'              => $application->pluginsDir,
			'Application\Library'              => $application->libraryDir,
		])->register();
	}

	/**
	 * Register specific services for the module.
	 */
	#[\Override]
	function registerServices(DiInterface $di): void {
		/**
		 * Start the session the first time some component request the session service
		 */
		$di->setShared('session', function() {
			$session = new SessionManager;
			$session->setAdapter(new Database($this->getDb(), 'sessions'));
			$session->start();
			return $session;
		});

		// Registering a dispatcher
		$di->set('dispatcher', function() {
			$dispatcher    = new Dispatcher;
			$eventsManager = new EventsManager;
			$dispatcher->setDefaultNamespace('Application\Frontend\Controllers');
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
						'controller' => 'home',
						'action'     => 'route404',
					]);
					return false;
				}
				return true;
			});
			$dispatcher->setEventsManager($eventsManager);
			return $dispatcher;
		});

		// Registering the view component
		$di->set('view', function() use($di) {
			$view = new View();
			$view->setViewsDir(APP_PATH . 'apps/frontend/views/');
			$view->registerEngines([
				'.volt' => function($view) use($di) {
					$volt = new Volt($view, $di);
					$volt->setOptions([
						'path'      => APP_PATH . 'apps/frontend/cache/',
						'separator' => '_',
					]);
					$volt->getCompiler()
						->addFunction('is_a', 'is_a')
						->addFunction('is_int', 'is_int')
						->addFunction('count', 'count')
						->addFunction('number_format', 'number_format')
						->addFunction('date', 'date')
						->addFunction('strtotime', 'strtotime')
						->addFunction('in_array', 'in_array')
						->addFunction('strip_tags', 'strip_tags')
						->addFunction('substr', 'substr');
					return $volt;
				},
			]);
			return $view;
		});

		$di->set('currentUser', fn() => User::findFirstById($this->getSession()->get('user_id')));

		$di->set('currentDatetime', function() {
			$currentDatetime = DateTimeImmutable::createFromFormat('U.u', number_format(microtime(true), 6, '.', ''));
			return $currentDatetime->setTimezone(new DateTimeZone($this->getConfig()->timezone));
		});
	}
}