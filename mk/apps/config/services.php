<?php

use Application\Library\Auth\JsonWebToken;
use Application\Library\View\SelectField;
use Phalcon\Annotations\Adapter\Memory as AnnotationsMemory;
use Phalcon\Annotations\AttributesReader;
use Phalcon\Assets\Manager as AssetsManager;
use Phalcon\Db\Adapter\Pdo\Postgresql;
use Phalcon\Flash\{Direct, Session};
use Phalcon\Html\Escaper;
use Phalcon\Html\TagFactory;
use Phalcon\Http\Request;
use Phalcon\Logger\Adapter\Stream;
use Phalcon\Logger\Logger;
use Phalcon\Mvc\Model\MetaData\Memory;
use Phalcon\Mvc\Model\Transaction\Manager as TransactionManager;
use Phalcon\Mvc\Url;

/**
 * Register the autoloader for the application library
 */
new Phalcon\Autoload\Loader()
	->setNamespaces(['Application\Library' => $config->application->libraryDir])
	->register();

/**
 * Application logger
 */
$di->set('logger', function() {
	$logger = new Logger('messages', [
		'main' => new Stream(APP_PATH . 'apps/logs/' . date('Y-m-d') . '.log'),
	]);
	$logger->setLogLevel(Logger::CRITICAL);
	return $logger;
});

$di->set('config', fn() => $config);

/**
 * Values are stored HTML-encoded by the "string" sanitizer, so output escaping
 * must not encode existing entities a second time (an edited "&amp;" would
 * otherwise grow on every save).
 */
$di->setShared('escaper', function() {
	$escaper = new Escaper();
	$escaper->setDoubleEncode(false);
	return $escaper;
});

/**
 * Form helpers for Volt templates: {{ tag.inputText(...) }}, {{ tag.form(...) }}, ...
 */
$di->setShared('tag', function() {
	$tag = new TagFactory($this->getShared('escaper'));
	$tag->set('selectField', fn() => new SelectField($tag));
	return $tag;
});

/**
 * A component that allows manage static resources such as css stylesheets or javascript libraries in a web application
 */
$di->set('assets', fn() => new AssetsManager($this->getShared('tag')), true);

/**
 * The URL component is used to generate all kind of urls in the application
 */
$di->set('url', function() {
	$url = new Url;
	$url->setBaseUri($this->getConfig()->application->baseUri);
	return $url;
}, true);

/**
 * Database connection is created based in the parameters defined in the configuration file
 */
$di->set('db', function() {
	$descriptor = $this->getConfig()->database->toArray();
	// Phalcon 5 copies "persistent" into PDO::ATTR_PERSISTENT but leaves it in the
	// descriptor, so it ends up in the DSN and libpq rejects it
	// ("invalid connection option"). Pass it only as the PDO option.
	if (!empty($descriptor['persistent'])) {
		$descriptor['options'][PDO::ATTR_PERSISTENT] = true;
	}
	unset($descriptor['adapter'], $descriptor['persistent']);
	return new Postgresql($descriptor);
});

$di->set('transactionManager', fn() => new TransactionManager);

/**
 * Models declare their table with the #[Source('table')] attribute; Phalcon 5.22+
 * reads it only when the annotations service uses the native PHP attributes reader.
 */
$di->setShared('annotations', function() {
	$annotations = new AnnotationsMemory();
	$annotations->setReader(new AttributesReader());
	return $annotations;
});

/**
 * If the configuration specify the use of metadata adapter use it or use memory otherwise
 */
$di->set('modelsMetadata', fn() => new Memory);

/**
 * Register the flash service with custom CSS classes
 */
$di->set('flash', function() {
	$flash = new Direct;
	$flash->setCssClasses([
		'error'   => 'alert alert-danger',
		'success' => 'alert alert-success',
		'notice'  => 'alert alert-info',
		'warning' => 'alert alert-warning',
	]);
	return $flash;
});

$di->set('flashSession', function() {
	$flash = new Session;
	$flash->setCssClasses([
		'error'   => 'alert alert-danger',
		'success' => 'alert alert-success',
		'notice'  => 'alert alert-info',
		'warning' => 'alert alert-warning',
	]);
	return $flash;
});

$di->set('request', fn() => new Request);

$di->set('currentDatetime', fn() => new DateTimeImmutable('now', new DateTimeZone($this->getConfig()->timezone)));

$di->set('jsonWebToken', fn() => new JsonWebToken(
	timestamp: (int) $this->getCurrentDatetime()->format('U'),
	secretKey: $this->getConfig()->encryptionKey,
));

$di->set('pictureRootUrl', fn() => $this->getRequest()->getScheme() . '://' . $this->getRequest()->getHttpHost() . '/assets/image/');