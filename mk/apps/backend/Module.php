<?php

namespace Application\Backend;

use Application\Library\Session\Adapter\Database;
use Application\Models\User;
use Phalcon\Autoload\Loader;
use Phalcon\Di\DiInterface;
use Phalcon\Events\Event;
use Phalcon\Events\Manager as EventsManager;
use Phalcon\Mvc\Dispatcher as MvcDispatcher;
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
			'Application\Backend\Controllers' => APP_PATH . 'apps/backend/controllers/',
			'Application\Backend\Forms'       => APP_PATH . 'apps/backend/forms',
			'Application\Models'              => $application->modelsDir,
			'Application\Plugins'             => $application->pluginsDir,
			'Application\Library'             => $application->libraryDir,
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
			// Create an EventsManager
			$dispatcher    = new MvcDispatcher;
			$eventsManager = new EventsManager;
			$dispatcher->setDefaultNamespace('Application\Backend\Controllers');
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
			$eventsManager->attach('dispatch:beforeException', function(Event $event, $dispatcher, \Throwable $exception) {
				if ($exception instanceof DispatchException || in_array($exception->getCode(), [DispatchException::EXCEPTION_HANDLER_NOT_FOUND, DispatchException::EXCEPTION_ACTION_NOT_FOUND])) {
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
			$view = new View;
			$view->setViewsDir(APP_PATH . 'apps/backend/views/');
			$view->registerEngines([
				'.volt' => function($view) use($di) {
					$volt = new Volt($view, $di);
					$volt->setOptions([
						'path'      => APP_PATH . 'apps/backend/cache/',
						'separator' => '_',
					]);
					$volt->getCompiler()
						->addFunction('ctype_digit', fn($resolvedArgs, $exprArgs) => 'ctype_digit((string) ' . $resolvedArgs . ')')
						->addFunction('in_array', 'in_array')
						->addFunction('count', 'count')
						->addFilter('count', fn($resolvedArgs, $exprArgs) => 'count(' . $resolvedArgs . ')')
						->addFilter('number_format', fn($resolvedArgs, $exprArgs) => 'number_format(' . $resolvedArgs . ')')
						->addFilter('datetime', fn($resolvedArgs, $exprArgs) => 'date("d M Y H:i", strtotime(' . $resolvedArgs . '))')
						->addFilter('strtr', fn($resolvedArgs, $exprArgs) => 'strtr(' . $resolvedArgs . ')')
						->addFilter('orElse', function($resolvedArgs, $exprArgs) use($volt) {
							$compiler       = $volt->getCompiler();
							$firstArgument  = $compiler->expression($exprArgs[0]['expr']);
							$secondArgument = $compiler->expression($exprArgs[1]['expr']);
							return $firstArgument . '?:' . $secondArgument;
						});
					return $volt;
				},
			]);
			return $view;
		});

		$di->set('currentUser', fn() => User::findFirstById($this->getSession()->get('user_id')));
	}
}
