<?php
use Phalcon\Di\FactoryDefault;
use Phalcon\Html\Escaper;
use Phalcon\Html\TagFactory;
use Phalcon\Mvc\View\Engine\Volt;
use Phalcon\Mvc\View\Simple;

define('APP_PATH', getcwd() . '/');
require APP_PATH . 'apps/library/View/SelectField.php';

class Bag {
	function __construct(private array $data = []) {}
	function __get($name) { return $this->data[$name] ?? null; }
	function __isset($name) { return isset($this->data[$name]); }
	function readAttribute($name) { return $this->data[$name] ?? null; }
}
class FlashStub { function output() { echo '<div class="alert alert-success">Contoh pesan flash</div>'; } }

$di = new FactoryDefault;
$di->setShared('escaper', function() { $e = new Escaper; $e->setDoubleEncode(false); return $e; });
$di->setShared('tag', function() use($di) {
	$tag = new TagFactory($di->getShared('escaper'));
	$tag->set('selectField', fn() => new Application\Library\View\SelectField($tag));
	return $tag;
});
$di->setShared('flashSession', fn() => new FlashStub);
$di->setShared('flash', fn() => new FlashStub);

function setup(Volt $volt, string $panel) {
	$c = $volt->getCompiler();
	if ($panel === 'backend') {
		$c->addFunction('ctype_digit', fn($r) => 'ctype_digit((string) ' . $r . ')')
			->addFunction('in_array', 'in_array')->addFunction('count', 'count')
			->addFilter('count', fn($r) => 'count(' . $r . ')')
			->addFilter('number_format', fn($r) => 'number_format(' . $r . ')')
			->addFilter('datetime', fn($r) => 'date("d M Y H:i", strtotime(' . $r . '))')
			->addFilter('strtr', fn($r) => 'strtr(' . $r . ')')
			->addFilter('orElse', function($r, $a) use($c) { return $c->expression($a[0]['expr']) . '?:' . $c->expression($a[1]['expr']); });
	} else {
		foreach (['is_a','is_int','count','number_format','date','strtotime','in_array','strip_tags','substr'] as $f) $c->addFunction($f, $f);
	}
}

function view(string $panel, $di): Simple {
	$view = new Simple;
	$view->setDI($di);
	$view->setViewsDir(APP_PATH . "apps/$panel/views/");
	@mkdir("/tmp/cache/$panel", 0777, true);
	$view->registerEngines(['.volt' => function($v) use($di, $panel) {
		$volt = new Volt($v, $di);
		$volt->setOptions(['path' => "/tmp/cache/$panel/", 'separator' => '_', 'always' => true]);
		setup($volt, $panel);
		return $volt;
	}]);
	return $view;
}

// 1. compile every template
$failed = 0;
foreach (['backend', 'frontend'] as $panel) {
	$volt = new Volt(new Simple, $di);
	setup($volt, $panel);
	$c = $volt->getCompiler();
	$c->setOptions(['separator' => '_']);
	$it = new RecursiveIteratorIterator(new RecursiveDirectoryIterator(APP_PATH . "apps/$panel/views"));
	foreach ($it as $f) {
		if ($f->getExtension() !== 'volt') continue;
		$out = '/tmp/compiled/' . $panel . str_replace(APP_PATH . "apps/$panel/views", '', $f->getPathname()) . '.php';
		@mkdir(dirname($out), 0777, true);
		try {
			$c->compileFile($f->getPathname(), $out);
			exec('php -l ' . escapeshellarg($out) . ' 2>&1', $lint, $rc);
			if ($rc) { $failed++; echo "LINT $panel: ", implode("\n", $lint), "\n"; }
			$lint = [];
		} catch (Throwable $e) {
			$failed++;
			echo "COMPILE $panel ", $f->getPathname(), ': ', $e->getMessage(), "\n";
		}
	}
}
echo "compile failures: $failed\n";

// 2. render sample pages
$user = (object) ['id' => 1, 'name' => 'Roy Situmorang', 'role' => (object) ['name' => 'Super Admin']];
$notification = (object) ['id' => 7, 'title' => 'Order #A1B2C3 baru masuk', 'adminTargetUrl' => '/admin/orders', 'merchantTargetUrl' => '/orders', 'created_at' => '2026-12-04 09:00:00', 'createdAt' => '2026-12-04 09:00:00'];
$menu = fn($p) => [
	['label' => 'Dashboard', 'icon' => 'house', 'link' => '', 'expanded' => false],
	['label' => 'Produk', 'icon' => 'mug-hot', 'expanded' => true, 'sub_items' => [
		['label' => 'Daftar Produk', 'link' => 'products'], ['label' => 'Kategori Produk', 'link' => 'product_categories']]],
	['label' => 'Order', 'icon' => 'cart-shopping', 'expanded' => false, 'sub_items' => [['label' => 'Daftar Order', 'link' => 'orders']]],
	['label' => 'Member', 'icon' => 'users', 'link' => 'users', 'expanded' => false],
	['label' => 'Pengaturan', 'icon' => 'wrench', 'link' => 'settings', 'expanded' => false],
];
$common = fn($p) => [
	'currentUser' => $user, 'menu' => $menu($p), 'unreadMessages' => [], 'unreadNotifications' => [$notification],
	'totalProfit' => 12345678, 'todayOrders' => 17, 'next' => '', 'nextUrl' => '', 'tokenKey' => 'k', 'token' => 't',
	'email' => '', 'mobilePhone' => '',
	'dailySales' => json_encode([['1 Des', 12], ['2 Des', 19], ['3 Des', 7], ['4 Des', 23]]),
	'monthlySales' => json_encode([['Okt', 320], ['Nov', 410], ['Des', 120]]),
	'annualSales' => json_encode([['2025', 3900], ['2026', 4800]]),
	'bestSales' => json_encode([['label' => 'Ayam Goreng', 'color' => '#198754', 'data' => [[1, 30], [2, 42], [3, 38]]], ['label' => 'Rendang', 'color' => '#fd7e14', 'data' => [[1, 20], [2, 25], [3, 41]]]]),
	'categories' => [1 => 'Lauk', 2 => 'Sayur'],
	'product' => (object) ['id' => null, 'productCategoryId' => 1, 'name' => 'Ayam Goreng', 'stockUnit' => 'porsi', 'description' => '<p>Ayam goreng bumbu kuning</p>', 'picture' => null, 'published' => 1],
	'activeTab' => 'product', 'action' => '/admin/products/create',
];
@mkdir(APP_PATH . 'public/_render', 0777, true);
$extra = [
	'users/create' => [
		'user' => new Bag(['name' => 'Budi', 'mobilePhone' => '08123456789', 'roleId' => 2, 'gender' => 'Pria', 'role' => new Bag(['name' => 'Merchant']), 'deliveryHours' => [8, 9]]),
		'roles' => [new Bag(['id' => 1, 'name' => 'Admin']), new Bag(['id' => 2, 'name' => 'Merchant'])],
		'genders' => ['Pria', 'Wanita'], 'provinces' => [1 => 'DKI Jakarta'], 'cities' => [1 => 'Jakarta Selatan'],
		'subdistricts' => [1 => 'Kebayoran Baru'], 'villages' => [1 => 'Senayan'], 'businessHours' => array_combine(range(6, 22), range(6, 22)),
	],
	'messages/show' => ['message' => new Bag(['id' => 3, 'subject' => 'Jadwal pengiriman', 'body' => "Halo,\npengiriman besok mulai jam 7.", 'createdAt' => '2026-12-04 08:15:00', 'sender' => new Bag(['name' => 'Siti'])])],
	'messages/create' => ['message' => new Bag([])],
	'messages/index' => ['messages' => [new Bag(['id' => 3, 'rank' => 1, 'subject' => 'Jadwal pengiriman', 'body' => 'Halo, pengiriman besok mulai jam 7.', 'createdAt' => '2026-12-04 08:15:00', 'sender' => new Bag(['name' => 'Siti'])])], 'page' => new Bag(['current' => 1, 'last' => 3]), 'pages' => [1, 2, 3], 'keyword' => ''],
	'orders/index' => ['orderStatus' => ['HOLD' => 'HOLD', 'COMPLETED' => 'COMPLETED'], 'currentStatus' => '', 'from' => '2026-12-01', 'to' => '2026-12-04', 'code' => '', 'mobilePhone' => '', 'pagination' => new Bag(['totalItems' => 0, 'current' => 1, 'last' => 1]), 'page' => new Bag(['totalItems' => 0, 'current' => 1, 'last' => 1]), 'totalFinalBill' => 0, 'totalAdminFee' => 0, 'orders' => [], 'pages' => [1]],
	'coverage_areas/index' => ['coverageArea' => new Bag([]), 'coverageAreas' => [], 'provinces' => [1 => 'DKI Jakarta'], 'currentCities' => [1 => 'Jakarta Selatan'], 'currentSubdistricts' => [1 => 'Kebayoran Baru'], 'currentVillages' => [1 => 'Senayan'], 'page' => new Bag(['current' => 1, 'last' => 1]), 'pages' => [1]],
];
foreach ([['backend', 'sessions/create', false], ['backend', 'home/index', true], ['backend', 'products/create', true], ['frontend', 'sessions/create', false], ['frontend', 'home/index', true], ['backend', 'users/create', true], ['backend', 'messages/index', true], ['backend', 'messages/show', true], ['backend', 'messages/create', true], ['backend', 'orders/index', true], ['frontend', 'coverage_areas/index', true]] as [$panel, $page, $auth]) {
	try {
		$vars = ($extra[$page] ?? []) + $common($panel);
		if (!$auth) $vars['currentUser'] = null;
		$view = view($panel, $di);
		$view->setVars($vars);
		$content = $view->render($page, $vars);
		file_put_contents(APP_PATH . "apps/$panel/views/zz_layout.volt", str_replace('{{ content() }}', '{{ pageContent }}', file_get_contents(APP_PATH . "apps/$panel/views/index.volt")));
		$html = $view->render('zz_layout', $vars + ['pageContent' => $content]);
		file_put_contents(APP_PATH . 'public/_render/' . $panel . '-' . str_replace('/', '-', $page) . '.html', $html);
		echo "rendered $panel $page\n";
	} catch (Throwable $e) {
		echo "RENDER $panel $page: ", $e->getMessage(), ' @ ', $e->getFile(), ':', $e->getLine(), "\n";
	}
}
