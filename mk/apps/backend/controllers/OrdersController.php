<?php

namespace Application\Backend\Controllers;

use Application\Models\{CoverageArea, Order, OrderProduct, Product, Role, Setting, User, UserProduct, Village};
use DateInterval;
use DatePeriod;
use DateTime;
use DateTimeImmutable;
use Ds\Map;
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class OrdersController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Order');
	}

	function indexAction() {
		$orders        = [];
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int', 1);
		$offset        = ($currentPage - 1) * $limit;
		$parameters    = [];
		$conditions    = [];
		$from          = null;
		$to            = null;
		$orderStatus   = Order::STATUS;
		$currentStatus = filter_var($this->dispatcher->getParam('status'), FILTER_VALIDATE_INT);
		if ($date = $this->dispatcher->getParam('from')) {
			try {
				$from         = new DateTimeImmutable($date)->format('Y-m-d');
				$conditions[] = "DATE(a.createdAt) >= '{$from}'";
			} catch (\Exception) {
				$from = null;
			}
		}
		if ($date = $this->dispatcher->getParam('to')) {
			try {
				$to           = new DateTimeImmutable($date)->format('Y-m-d');
				$conditions[] = "DATE(a.createdAt) <= '{$to}'";
			} catch (\Exception) {
				$to = null;
			}
		}
		if ($code = $this->dispatcher->getParam('code', 'int')) {
			$conditions[] = "a.code = '{$code}'";
		}
		if (is_int($currentStatus) && array_key_exists($currentStatus, $orderStatus)) {
			$conditions[] = "a.status = {$currentStatus}";
		}
		if ($conditions) {
			$parameters[] = implode(' AND ', $conditions);
		}
		if ($mobilePhone = $this->dispatcher->getParam('mobile_phone')) {
			$conditions[] = "b.mobilePhone = '{$mobilePhone}'";
		}
		$parameters['order'] = 'a.id DESC';
		$builder             = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.code',
				'a.name',
				'a.email',
				'a.address',
				'a.villageId',
				'buyerPhone'      => 'a.mobilePhone',
				'merchantName'    => 'b.name',
				'merchantCompany' => 'b.company',
				'merchantPhone'   => 'b.mobilePhone',
				'a.status',
				'a.finalBill',
				'a.merchantId',
				'a.buyerId',
				'a.adminFee',
				'a.originalBill',
				'a.ipAddress',
				'a.couponId',
				'a.scheduledDelivery',
				'a.actualDelivery',
				'a.note',
				'a.createdAt',
			])
			->addFrom(Order::class, 'a')
			->join(User::class, 'a.merchantId = b.id', 'b')
			->orderBy($parameters['order']);
		if ($conditions) {
			$builder->where(implode(' AND ', $conditions));
		}
		$pagination = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$orders[] = $item;
		}
		$totals = $this->modelsManager->createBuilder()
			->columns(['finalBill' => 'SUM(a.finalBill)', 'adminFee' => 'SUM(a.adminFee)'])
			->from(['a' => Order::class])
			->where($parameters[0] ?? '')
			->getQuery()
			->getSingleResult();
		$this->view->setVars([
			'orders'               => $orders,
			'pages'                => $this->_setPaginationRange($pagination),
			'pagination'           => $pagination,
			'from'                 => $from,
			'to'                   => $to,
			'orderStatus'          => $orderStatus,
			'currentStatus'        => $currentStatus,
			'code'                 => $code,
			'mobilePhone'          => $mobilePhone,
			'totalFinalBill'       => $totals->finalBill ?? 0,
			'totalAdminFee'        => $totals->adminFee ?? 0,
			'totalOrders'          => $this->db->fetchColumn('SELECT COUNT(1) FROM orders'),
			'pendingOrders'        => $this->db->fetchOne('SELECT COUNT(1) AS total, COALESCE(SUM(final_bill), 0) AS bill FROM orders WHERE status = 0'),
			'completedOrders'      => $this->db->fetchOne('SELECT COUNT(1) AS total, COALESCE(SUM(final_bill), 0) AS bill FROM orders WHERE status = 1'),
			'totalCancelledOrders' => $this->db->fetchColumn('SELECT COUNT(1) FROM orders WHERE status = -1'),
		]);
	}

	function showAction($id) {
		if (!$order = Order::findFirst(['code = ?0 OR id = ?1', 'bind' => [$id, $id]])) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		$order->writeAttribute('status', Order::STATUS[$order->status]);
		$this->view->setVars([
			'order'   => $order,
			'village' => Village::findFirst($order->villageId),
		]);
	}

	function completeAction($id) {
		if (!$this->request->isPost() || !($order = Order::findFirst(['status = 0 AND (code = ?0 OR id = ?1)', 'bind' => [$id, $id]]))) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		$order->complete();
		$this->flashSession->success('Order #' . $order->code . ' telah selesai');
		return $this->response->redirect("/admin/orders/{$order->code}");
	}

	function cancelAction($id) {
		if (!$this->request->isPost() || !($order = Order::findFirst(['status = 0 AND (code = ?0 OR id = ?1)', 'bind' => [$id, $id]]))) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		if ($order->cancel($this->request->getPost('cancellation_reason'))) {
			$this->flashSession->success('Order #' . $order->code . ' telah dicancel');
		}
		foreach ($order->getMessages() as $error) {
			$this->flashSession->error($error);
		}
		return $this->response->redirect("/admin/orders/{$order->code}");
	}

	function printAction($id) {
		if (!$this->request->isPost() || !($order = Order::findFirst(['status = 1 AND (code = ?0 OR id = ?1)', 'bind' => [$id, $id]]))) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		$this->view->order = $order;
	}

	function createAction() {
		if (!($buyerId = $this->dispatcher->getParam('buyer_id', 'int')) || !($buyer = User::findFirst(['status = 1 AND roleId = ?0 AND id = ?1', 'bind' => [Role::BUYER, $buyerId]]))) {
			$this->flashSession->error('Pembeli tidak ditemukan.');
			return $this->response->redirect('/admin/orders');
		}
		if ($this->session->has('order')) {
			$newOrder = unserialize($this->session->get('order'));
			if ($newOrder->hasKey('buyer_id') && $newOrder->get('buyer_id') != $buyer->id) {
				$newOrder->get('cart')->clear();
			}
		} else {
			$newOrder = new Map;
			$newOrder->put('buyer_id', $buyer->id);
			$newOrder->put('cart', new Map);
		}
		if ($this->request->isPost()) {
			$transaction = null;
			try {
				if ($newOrder->get('cart')->isEmpty()) {
					throw new \Exception('Keranjang belanja masih kosong!');
				}
				$orders          = [];
				$total           = 0;
				$coupon          = null;
				$discount        = 0;
				$minimumPurchase = Setting::findFirstByName('minimum_purchase')->value;
				try {
					$scheduledDelivery = new DateTime($newOrder->get('scheduled_delivery'), $this->currentDatetime->getTimezone());
				} catch (\Exception) {
					throw new \Exception('Tanggal/jam pengantaran tidak valid!');
				}
				if ($newOrder->hasKey('coupon_id')) {
					$params = [<<<QUERY
						SELECT
							a.id,
							a.code,
							a.price_discount,
							a.discount_type,
							a.multiple_use,
							a.minimum_purchase,
							d.version AS minimum_version,
							a.maximum_usage,
							COUNT(DISTINCT b.id) AS personal_usage,
							COUNT(DISTINCT c.id) AS total_usage
						FROM
							coupons a
							LEFT JOIN orders b ON a.id = b.coupon_id AND b.status != '-1' AND b.buyer_id = ?
							LEFT JOIN orders c ON a.id = c.coupon_id AND c.status != '-1'
							LEFT JOIN releases d ON a.release_id = d.id
						WHERE
							a.status = '1' AND
							a.effective_date <= ? AND
							a.expiry_date > ? AND
							a.id = ?
						GROUP BY a.id, d.version
QUERY
						,
						$buyer->id,
						$this->currentDatetime->format('Y-m-d'),
						$this->currentDatetime->format('Y-m-d'),
						$newOrder->get('coupon_id'),
					];
					$coupon = $this->db->fetchOne(array_shift($params), Db::FETCH_OBJ, $params);
					if (!$coupon) {
						throw new \Exception('Voucher tidak valid!');
					} else if ($coupon->maximum_usage && $coupon->total_usage >= $coupon->maximum_usage) {
						throw new \Exception('Pemakaian voucher udah melebihi batas maksimal!');
					} else if (!$coupon->multiple_use && $coupon->personal_usage >= 1) {
						throw new \Exception('Voucher cuma berlaku untuk sekali pemakaian!');
					}
				}
				foreach ($newOrder->get('cart') as $merchantId => $items) {
					$params = [<<<QUERY
						SELECT
							a.id,
							a.company,
							b.shipping_cost,
							a.minimum_purchase
						FROM
							users a
							JOIN coverage_area b ON a.id = b.user_id
						WHERE
							a.status = 1 AND
							a.role_id = ? AND
							a.id = ? AND
							b.village_id = ?
QUERY
						, Role::MERCHANT, $merchantId, $buyer->villageId];
					$merchant = $this->db->fetchOne(array_shift($params), Db::FETCH_OBJ, $params);
					if (!$merchant) {
						throw new \Exception('Merchant tidak valid!');
					}
					$order                      = new Order;
					$orderProducts              = [];
					$order->merchantId          = $merchant->id;
					$order->name                = $buyer->name;
					$order->mobilePhone         = $buyer->mobilePhone;
					$order->address             = $this->request->getPost('address');
					$order->villageId           = $buyer->villageId;
					$order->subdistrictId       = $buyer->subdistrictId;
					$order->originalBill        = 0;
					$order->scheduledDelivery   = $scheduledDelivery->format('Y-m-d H:i:s');
					$order->note                = null;
					$order->buyerId             = $buyer->id;
					$order->createdBy           = $this->currentUser->id;
					$transaction              ??= $this->transactionManager->get();
					$order->setTransaction($transaction);
					foreach ($items as $userProductId => $quantity) {
						$product = $this->db->fetchOne('SELECT b.id, b.name, b.stock_unit, a.price, a.stock FROM user_product a JOIN products b ON a.product_id = b.id WHERE a.published = 1 AND b.published = 1 AND a.price > 0 AND a.stock > 0 AND a.user_id = ? AND a.id = ?', Db::FETCH_OBJ, [$merchant->id, $userProductId]);
						if (!$product) {
							throw new \Exception('Produk tidak valid!');
						}
						$orderProduct             = new OrderProduct;
						$orderProduct->productId  = $product->id;
						$orderProduct->name       = $product->name;
						$orderProduct->price      = $product->price;
						$orderProduct->stockUnit  = $product->stock_unit;
						$orderProduct->quantity   = min(max($quantity, 0), $product->stock);
						$orderProduct->createdBy  = $this->currentUser->id;
						$order->originalBill     += $orderProduct->quantity * $product->price;
						$orderProducts[]          = $orderProduct;
					}
					if ($order->originalBill < $merchant->minimum_purchase) {
						throw new \Exception('Belanja di ' . $merchant->company . ' minimal Rp. ' . number_format($merchant->minimum_purchase) . ' untuk dapat diproses!');
					}
					$order->finalBill     = $order->originalBill;
					$order->discount      = 0;
					$order->shippingCost  = $merchant->shipping_cost;
					$order->orderProducts = $orderProducts;
					if (!$order->validation()) {
						foreach ($order->getMessages() as $error) {
							$this->flashSession->error($error);
						}
						throw new \Exception('Order tidak valid!');
					}
					$total    += $order->finalBill;
					$orders[]  = $order;
				}
				if ($total < $minimumPurchase) {
					throw new \Exception('Belanja minimal Rp. ' . number_format($minimumPurchase) . ' untuk dapat diproses!');
				}
				if ($coupon) {
					if ($total < $coupon->minimum_purchase) {
						throw new \Exception('Voucher ' . $coupon->code . ' berlaku untuk belanja minimal Rp. ' . number_format($coupon->minimum_purchase) . '!');
					}
					$discount = $coupon->discount_type == 1 ? $coupon->price_discount : ceil($coupon->price_discount * $total / 100);
				}
				foreach ($orders as $order) {
					if ($discount) {
						$order->couponId = $coupon->id;
					}
					$order->discount  = min($order->finalBill, $discount);
					$order->finalBill = $order->finalBill - $order->discount + $order->shippingCost;
					$discount         = max($discount - $order->discount, 0);
					if (!$order->create()) {
						throw new \Exception(implode(' ', array_map(strval(...), $order->getMessages())) ?: 'Order gagal disimpan!');
					}
				}
				$params = [];
				if ($buyer->name != $this->request->getPost('name')) {
					$params['name'] = $this->request->getPost('name');
				}
				if (!$buyer->address || $buyer->address != $this->request->getPost('address')) {
					$params['address'] = $this->request->getPost('address');
				}
				if ($params) {
					$buyer->assign($params)->update();
				}
				// the orders were saved in one transaction; without a commit it is rolled back when the request ends
				$transaction?->commit();
				$this->flashSession->success('Order berhasil ditambah!');
				return $this->response->redirect('/admin/orders');
			} catch (\Exception $e) {
				if ($transaction?->isValid()) {
					$transaction->rollback();
				}
				$this->flashSession->error($e->getMessage());
			}
		}
		$order               = new Order;
		$order->originalBill = 0;
		$order->shippingCost = 0;
		$order->discount     = 0;
		$order->finalBill    = 0;
		$orderProducts       = [];
		$deliveryDatetimes   = [];
		$coupons             = [];
		$productCategories   = [];
		$productCategoryId   = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword             = $this->dispatcher->getParam('keyword');
		$currentPage         = $this->dispatcher->getParam('page', 'int', 1);
		$limit               = 15;
		$products            = [];
		$result              = $this->db->query("SELECT a.id, a.name, COUNT(b.id) AS total_products FROM product_categories a LEFT JOIN products b ON a.id = b.product_category_id GROUP BY a.id ORDER BY a.name");
		$builder             = $this->modelsManager->createBuilder()
			->columns([
				'b.id',
				'a.name',
				'a.stockUnit',
				'a.picture',
				'a.thumbnails',
				'b.price',
				'b.stock',
				'c.company',
				'c.mobilePhone',
				'c.address',
			])
			->from(['a' => Product::class])
			->join(UserProduct::class, 'a.id = b.productId', 'b')
			->join(User::class, 'b.userId = c.id', 'c')
			->join(CoverageArea::class, 'c.id = d.userId', 'd')
			->where("d.villageId = {$buyer->villageId}")
			->andWhere('a.published = 1')
			->andWhere('b.published = 1')
			->andWhere('b.price > 0')
			->andWhere('b.stock > 0')
			->andWhere('c.status = 1')
			->orderBy('a.name, a.stockUnit, c.company');
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$productCategories[$row->id] = $row->name . ' (' . $row->total_products . ')';
		}
		if ($productCategoryId) {
			$builder->andWhere("a.productCategoryId = {$productCategoryId}");
		}
		if ($keyword) {
			$builder->andWhere("a.name ILIKE '%{$keyword}%'");
		}
		if (!$newOrder->get('cart')->isEmpty()) {
			$shippingCosts   = [];
			$currentDatetime = new DateTime($this->currentDatetime->format('c'));
			$currentHour     = $currentDatetime->format('G');
			$minimumHour     = $currentHour + ($currentDatetime->format('i') > 29 ? 2 : 1);
			$periods         = new DatePeriod($currentDatetime, new DateInterval('P1D'), 1);
			foreach ($newOrder->get('cart') as $merchantId => $items) {
				foreach ($items as $userProductId => $quantity) {
					$product = $this->db->fetchOne(<<<QUERY
						SELECT
							b.id,
							a.name,
							a.stock_unit,
							b.price,
							b.stock,
							c.company,
							c.mobile_phone,
							c.address,
							d.shipping_cost
						FROM
							products a
							JOIN user_product b ON a.id = b.product_id
							JOIN users c ON b.user_id = c.id
							JOIN coverage_area d ON c.id = d.user_id
						WHERE
							d.village_id = {$buyer->villageId}
							AND a.published = 1
							AND b.published = 1
							AND b.price > 0
							AND b.stock > 0
							AND c.status = 1
							AND b.user_id = {$merchantId}
							AND b.id = {$userProductId}
QUERY
						, Db::FETCH_OBJ
					);
					$range                        = range(1, min($product->stock, 10));
					$product->quantities          = array_combine($range, $range);
					$product->quantity            = min($quantity, $product->stock);
					$order->originalBill         += $product->price * $product->quantity;
					$orderProducts[]              = $product;
					$shippingCosts[$merchantId] ??= $product->shipping_cost;
				}
				$builder->andWhere('b.id NOT IN(' . $items->keys()->join(',') . ')');
			}
			$order->shippingCost += array_sum(array_values($shippingCosts));
			$order->finalBill     = $order->originalBill + $order->shippingCost;
			if ($newOrder->hasKey('coupon_id')) {
				$params = [<<<QUERY
					SELECT
						a.id,
						a.code,
						a.price_discount,
						a.discount_type,
						a.multiple_use,
						a.minimum_purchase,
						a.maximum_usage,
						COUNT(DISTINCT b.id) AS personal_usage,
						COUNT(DISTINCT c.id) AS total_usage
					FROM
						coupons a
						LEFT JOIN orders b ON a.id = b.coupon_id AND b.status != '-1' AND b.buyer_id = ?
						LEFT JOIN orders c ON a.id = c.coupon_id AND c.status != '-1'
					WHERE
						a.status = '1' AND
						a.effective_date <= ? AND
						a.expiry_date > ? AND
						a.id = ?
					GROUP BY a.id
QUERY
					,
					$buyer->id,
					$this->currentDatetime->format('Y-m-d'),
					$this->currentDatetime->format('Y-m-d'),
					$newOrder->get('coupon_id'),
				];
				$coupon = $this->db->fetchOne(array_shift($params), Db::FETCH_OBJ, $params);
				if ($coupon &&
					(($coupon->maximum_usage && $coupon->total_usage < $coupon->maximum_usage) &&
					($coupon->multiple_use || !$coupon->personal_usage < 1) &&
					($coupon->minimum_purchase && $order->originalBill >= $coupon->minimum_purchase))) {
					$order->couponId   = $coupon->id;
					$order->discount  += $coupon->discount_type ? $coupon->price_discount : ceil($coupon->price_discount * $order->originalBill / 100.0);
					$order->finalBill -= $order->discount;
				}
			}
			$query = <<<QUERY
				SELECT
					a.id,
					a.open_on_sunday,
					a.open_on_monday,
					a.open_on_tuesday,
					a.open_on_wednesday,
					a.open_on_thursday,
					a.open_on_friday,
					a.open_on_saturday,
					a.business_opening_hour,
					a.business_closing_hour,
					a.delivery_hours
				FROM
					users a
					JOIN roles b ON a.role_id = b.id
					JOIN coverage_area c ON a.id = c.user_id
					JOIN user_product d ON a.id = d.user_id
					JOIN products e ON d.product_id = e.id
				WHERE
					a.status = 1 AND
					b.name = 'Merchant' AND
					c.village_id = {$buyer->village->id}
QUERY
					. ' AND a.id IN(' . $newOrder->get('cart')->keys()->join(',') . ') GROUP BY a.id';
			$result = $this->db->query($query);
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($item = $result->fetch()) {
				$deliveryHours = preg_split('/,/', (string) $item->delivery_hours, -1, PREG_SPLIT_NO_EMPTY);
				if (!$deliveryHours) {
					continue;
				}
				$deliveryDatetimes[$item->id] = [];
				foreach ($periods as $date) {
					if ($date == $currentDatetime && $currentHour >= max($deliveryHours)) {
						continue;
					}
					foreach ($deliveryHours as $hour) {
						if ($date == $currentDatetime && $hour < $minimumHour) {
							continue;
						}
						$date->setTime($hour, 0);
						$datetime = $date->format('Y-m-d H:i:s');
						$deliveryDatetimes[$item->id][$datetime] = $datetime;
					}
				}
			}
			$totalMerchants = count(array_keys($deliveryDatetimes));
			if ($totalMerchants > 1) {
				$deliveryDatetimes = array_intersect(...array_values($deliveryDatetimes));
			} else {
				$deliveryDatetimes = array_shift($deliveryDatetimes) ?? [];
			}
			if (!$newOrder->hasKey('scheduled_delivery') || !in_array($newOrder->get('scheduled_delivery'), $deliveryDatetimes)) {
				$newOrder->put('scheduled_delivery', $deliveryDatetimes[0] ?? null);
				$this->session->set('order', serialize($newOrder));
			}
			$order->scheduledDelivery = $newOrder->get('scheduled_delivery');
		}
		$params = [<<<QUERY
			SELECT
				a.id,
				a.code,
				a.price_discount,
				a.discount_type,
				a.multiple_use,
				a.minimum_purchase,
				a.maximum_usage,
				COUNT(DISTINCT b.id) AS personal_usage,
				COUNT(DISTINCT c.id) AS total_usage
			FROM
				coupons a
				LEFT JOIN orders b ON a.id = b.coupon_id AND b.status != '1' AND b.buyer_id = ?
				LEFT JOIN orders c ON a.id = c.coupon_id AND c.status != '1'
			WHERE
				a.status = '1' AND
				a.effective_date <= ? AND
				a.expiry_date > ?
			GROUP BY a.id
			ORDER BY a.code
QUERY
			,
			$buyer->id,
			$this->currentDatetime->format('Y-m-d'),
			$this->currentDatetime->format('Y-m-d'),
		];
		$result = $this->db->query(array_shift($params), $params);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			if (($row->maximum_usage && $row->total_usage >= $row->maximum_usage) ||
				(!$row->multiple_use && $row->personal_usage >= 1)) {
				continue;
			}
			$coupons[$row->id] = $row->code . ' / diskon ' . ($row->discount_type ? number_format($row->price_discount) : $row->price_discount . ' %') . ($row->minimum_purchase ? ' / min. order ' . number_format($row->minimum_purchase) : '');
		}
		$pagination = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			if ($item->picture) {
				$item->thumbnails = array_filter(explode(',', $item->thumbnails));
			}
			$range            = range(1, min($item->stock, 10));
			$item->quantities = array_combine($range, $range);
			$products[]       = $item;
		}
		$this->view->setVars([
			'order'             => $order,
			'orderProducts'     => $orderProducts,
			'buyer'             => $buyer,
			'productCategories' => $productCategories,
			'deliveryDatetimes' => $deliveryDatetimes,
			'coupons'           => $coupons,
			'products'          => $products,
			'productCategoryId' => $productCategoryId,
			'keyword'           => $keyword,
			'pagination'        => $pagination,
			'pages'             => $this->_setPaginationRange($pagination),
		]);
	}

	function addProductAction() {
		if (!$this->request->isPost() || !($buyerId = $this->dispatcher->getParam('buyer_id', 'int')) || !($buyer = User::findFirst(['status = 1 AND roleId = ?0 AND id = ?1', 'bind' => [Role::BUYER, $buyerId]]))) {
			$this->flashSession->error('Pembeli tidak ditemukan.');
			return $this->response->redirect('/admin/orders');
		}
		$productCategoryId = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword           = $this->dispatcher->getParam('keyword');
		$page              = $this->dispatcher->getParam('page', 'int');
		try {
			$userProductId = $this->request->getPost('user_product_id', 'int');
			$quantity      = max($this->request->getPost('quantity', 'int'), 0);
			if ($userProductId && $quantity) {
				$query = <<<QUERY
					SELECT
						b.user_id,
						b.price,
						b.stock
					FROM
						products a
						JOIN user_product b ON a.id = b.product_id
						JOIN users c ON b.user_id = c.id
						JOIN coverage_area d ON c.id = d.user_id
					WHERE
						d.village_id = {$buyer->villageId}
						AND a.published = 1
						AND b.published = 1
						AND b.price > 0
						AND b.stock > 0
						AND c.status = 1
						AND b.id = {$userProductId}
QUERY;
				if ($productCategoryId) {
					$query .= " AND a.product_category_id = {$productCategoryId}";
				}
				if ($keyword) {
					$query .= " AND a.name ILIKE '%{$keyword}%'";
				}
				$query .= ' LIMIT 1 OFFSET 0';
				if (!$userProduct = $this->db->fetchOne($query, Db::FETCH_OBJ)) {
					throw new \Exception('Produk tidak ditemukan.');
				}
				if ($this->session->has('order')) {
					$newOrder = unserialize($this->session->get('order'));
					if ($newOrder->hasKey('buyer_id') && $newOrder->get('buyer_id') != $buyer->id) {
						$newOrder->get('cart')->clear();
					}
				} else {
					$newOrder = new Map;
					$newOrder->put('cart', new Map);
				}
				if (!$newOrder->get('cart')->hasKey($userProduct->user_id)) {
					$newOrder->get('cart')->put($userProduct->user_id, new Map);
				}
				$newOrder->get('cart')->get($userProduct->user_id)->put($userProductId, min($quantity, $userProduct->stock));
				$newOrder->put('buyer_id', $buyer->id);
				$this->session->set('order', serialize($newOrder));
				$this->flashSession->success('Produk berhasil ditambahkan.');
			}
		} catch (\Exception $e) {
			$this->flashSession->error($e->getMessage());
		}
		return $this->response->redirect("/admin/orders/create/buyer_id:{$buyer->id}" . ($productCategoryId ? "/product_category_id:{$productCategoryId}" : '') . ($keyword ? "/keyword:{$keyword}" : '') . ($page && $page > 1 ? "/page:{$page}" : ''));
	}

	function removeProductAction() {
		if (!$this->request->isPost() || !($buyerId = $this->dispatcher->getParam('buyer_id', 'int')) || !($buyer = User::findFirst(['status = 1 AND roleId = ?0 AND id = ?1', 'bind' => [Role::BUYER, $buyerId]]))) {
			$this->flashSession->error('Pembeli tidak ditemukan.');
			return $this->response->redirect('/admin/orders');
		}
		$productCategoryId = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword           = $this->dispatcher->getParam('keyword');
		$page              = $this->dispatcher->getParam('page', 'int');
		$userProductId     = $this->request->getPost('user_product_id', 'int');
		if ($this->session->has('order') && $userProductId) {
			$newOrder = unserialize($this->session->get('order'));
			$query    = <<<QUERY
				SELECT
					b.id,
					b.user_id,
					b.price,
					b.stock
				FROM
					products a
					JOIN user_product b ON a.id = b.product_id
					JOIN users c ON b.user_id = c.id
					JOIN coverage_area d ON c.id = d.user_id
				WHERE
					d.village_id = {$buyer->villageId}
					AND a.published = 1
					AND b.published = 1
					AND b.price > 0
					AND b.stock > 0
					AND c.status = 1
					AND b.id = {$userProductId}
QUERY;
			if ($productCategoryId) {
				$query .= " AND a.product_category_id = {$productCategoryId}";
			}
			if ($keyword) {
				$query .= " AND a.name ILIKE '%{$keyword}%'";
			}
			$query .= ' LIMIT 1 OFFSET 0';
			if ($userProduct = $this->db->fetchOne($query, Db::FETCH_OBJ)) {
				if ($newOrder->get('buyer_id') != $buyer->id) {
					$newOrder->put('buyer_id', $buyer->id);
					$newOrder->get('cart')->clear();
				} else if ($newOrder->get('cart')->hasKey($userProduct->user_id) && $newOrder->get('cart')->get($userProduct->user_id)->hasKey(strval($userProduct->id))) {
					$newOrder->get('cart')->get($userProduct->user_id)->remove(strval($userProduct->id));
					if ($newOrder->get('cart')->get($userProduct->user_id)->isEmpty()) {
						$newOrder->get('cart')->remove($userProduct->user_id);
					}
					if ($newOrder->get('cart')->isEmpty() && $newOrder->hasKey('coupon_id')) {
						$newOrder->remove('coupon_id');
					}
				}
			}
			$this->session->set('order', serialize($newOrder));
		}
		return $this->response->redirect("/admin/orders/create/buyer_id:{$buyer->id}" . ($productCategoryId ? "/product_category_id:{$productCategoryId}" : '') . ($keyword ? "/keyword:{$keyword}" : '') . ($page && $page > 1 ? "/page:{$page}" : ''));
	}

	function applyCouponAction() {
		if (!$this->request->isPost() || !($buyerId = $this->dispatcher->getParam('buyer_id', 'int')) || !($buyer = User::findFirst(['status = 1 AND roleId = ?0 AND id = ?1', 'bind' => [Role::BUYER, $buyerId]]))) {
			$this->flashSession->error('Pembeli tidak ditemukan.');
			return $this->response->redirect('/admin/orders');
		}
		$productCategoryId = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword           = $this->dispatcher->getParam('keyword');
		$page              = $this->dispatcher->getParam('page', 'int');
		$couponId          = $this->request->getPost('coupon_id', 'int');
		if ($this->session->has('order')) {
			$newOrder = unserialize($this->session->get('order'));
			if ($newOrder->get('buyer_id') != $buyer->id) {
				$newOrder->put('buyer_id', $buyer->id);
				$newOrder->get('cart')->clear();
			} else {
				$total = 0;
				foreach ($newOrder->get('cart') as $merchantId => $items) {
					if ($this->db->fetchColumn(<<<QUERY
						SELECT
							COUNT(1)
						FROM
							users a
							JOIN coverage_area b ON a.id = b.user_id
						WHERE
							a.status = 1 AND
							a.role_id = ? AND
							a.id = ? AND
							b.village_id = ?
QUERY
						, [Role::MERCHANT, $merchantId, $buyer->villageId])) {
						foreach ($items as $userProductId => $quantity) {
							$product = $this->db->fetchOne('SELECT a.price, a.stock FROM user_product a JOIN products b ON a.product_id = b.id WHERE a.published = 1 AND b.published = 1 AND a.price > 0 AND a.stock > 0 AND a.user_id = ? AND a.id = ?', Db::FETCH_OBJ, [$merchantId, $userProductId]);
							if ($product) {
								$total += min(max($quantity, 0), $product->stock) * $product->price;
							}
						}
					}
				}
				if ($couponId && ($coupon = $this->db->fetchOne(<<<QUERY
					SELECT
						a.id,
						a.code,
						a.price_discount,
						a.discount_type,
						a.multiple_use,
						a.minimum_purchase,
						a.maximum_usage,
						COUNT(DISTINCT b.id) AS personal_usage,
						COUNT(DISTINCT c.id) AS total_usage
					FROM
						coupons a
						LEFT JOIN orders b ON a.id = b.coupon_id AND b.status != '-1' AND b.buyer_id = ?
						LEFT JOIN orders c ON a.id = c.coupon_id AND c.status != '-1'
					WHERE
						a.status = '1' AND
						a.effective_date <= ? AND
						a.expiry_date > ? AND
						a.id = ?
					GROUP BY a.id
QUERY
					,
					Db::FETCH_OBJ, [
						$buyer->id,
						$this->currentDatetime->format('Y-m-d'),
						$this->currentDatetime->format('Y-m-d'),
						$couponId,
					])) &&
					(($coupon->maximum_usage && $coupon->total_usage < $coupon->maximum_usage) &&
					($coupon->multiple_use || $coupon->personal_usage < 1) &&
					$total >= $coupon->minimum_purchase)) {
					$newOrder->put('coupon_id', $coupon->id);
				} else if ($newOrder->hasKey('coupon_id')) {
					$newOrder->remove('coupon_id');
				}
			}
			$this->session->set('order', serialize($newOrder));
		}
		return $this->response->redirect("/admin/orders/create/buyer_id:{$buyer->id}" . ($productCategoryId ? "/product_category_id:{$productCategoryId}" : '') . ($keyword ? "/keyword:{$keyword}" : '') . ($page && $page > 1 ? "/page:{$page}" : ''));
	}

	function setDeliveryAction() {
		if (!$this->request->isPost() || !($buyerId = $this->dispatcher->getParam('buyer_id', 'int')) || !($buyer = User::findFirst(['status = 1 AND roleId = ?0 AND id = ?1', 'bind' => [Role::BUYER, $buyerId]]))) {
			$this->flashSession->error('Pembeli tidak ditemukan.');
			return $this->response->redirect('/admin/orders');
		}
		$productCategoryId = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword           = $this->dispatcher->getParam('keyword');
		$page              = $this->dispatcher->getParam('page', 'int');
		$scheduledDelivery = $this->request->getPost('scheduled_delivery');
		if ($this->session->has('order')) {
			$newOrder = unserialize($this->session->get('order'));
			if ($newOrder->get('buyer_id') != $buyer->id) {
				$newOrder->put('buyer_id', $buyer->id);
				$newOrder->get('cart')->clear();
			}
			if ($scheduledDelivery) {
				$newOrder->put('scheduled_delivery', $scheduledDelivery);
				$this->session->set('order', serialize($newOrder));
			}
		}
		return $this->response->redirect("/admin/orders/create/buyer_id:{$buyer->id}" . ($productCategoryId ? "/product_category_id:{$productCategoryId}" : '') . ($keyword ? "/keyword:{$keyword}" : '') . ($page && $page > 1 ? "/page:{$page}" : ''));
	}
}