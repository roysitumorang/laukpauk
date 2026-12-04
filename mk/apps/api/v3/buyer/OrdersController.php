<?php

namespace Application\Api\V3\Buyer;

use Application\Models\Enum\OrderStatus;
use Application\Models\{Device, Order, OrderProduct, Release, Role, User, Setting, Village};
use DateTime;
use Phalcon\Db\Enum as Db;

class OrdersController extends ControllerBase {
	function indexAction() {
		$orders      = [];
		$limit       = 10;
		$page        = $this->dispatcher->getParam('page', 'int');
		$currentPage = $page > 0 ? $page : 1;
		$offset      = ($currentPage - 1) * $limit;
		$result      = $this->db->query(<<<QUERY
			SELECT
				a.id,
				a.code,
				a.status,
				a.final_bill,
				a.scheduled_delivery,
				b.company,
				b.address
			FROM
				orders a
				JOIN users b ON a.merchant_id = b.id
			WHERE a.buyer_id = {$this->_currentUser->id}
			ORDER BY a.id DESC
			LIMIT {$limit} OFFSET {$offset}
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($order = $result->fetch()) {
			$schedule        = new DateTime($order->scheduled_delivery, $this->currentDatetime->getTimezone());
			$order->delivery = [
				'day'    => $this->_dateFormatter->format($schedule),
				'hour'   => $schedule->format('G'),
				'status' => OrderStatus::deliveryLabelOf($order->status),
			];
			$order->merchant = [
				'company' => $order->company,
				'address' => $order->address,
			];
			unset($order->status, $order->company, $order->address);
			$orders[] = $order;
		}
		$this->_response['status']                          = 1;
		$this->_response['data']['orders']                  = $orders;
		$this->_response['data']['total_new_notifications'] = $this->_currentUser->totalNewNotifications();
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function checkAction() {
		try {
			if (!$this->request->isPost()) {
				throw new \Exception('Request tidak valid!');
			}
			if (!$this->_post->orders) {
				throw new \Exception('Order item kosong!');
			}
			$total           = 0;
			$minimumPurchase = Setting::findFirstByName('minimum_purchase')->value;
			foreach ($this->_post->orders as $cart) {
				$params = [<<<QUERY
					SELECT
						a.id,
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
					, Role::MERCHANT, $cart->merchant_id, $this->_currentUser->village->id];
				$merchant = $this->db->fetchOne(array_shift($params), Db::FETCH_OBJ, $params);
				if (!$merchant) {
					throw new \Exception('Order Anda tidak valid!');
				}
				$purchase = 0;
				foreach ($cart->products as $item) {
					$product = $this->db->fetchOne('SELECT b.id, b.name, b.stock_unit, a.price, a.stock FROM user_product a JOIN products b ON a.product_id = b.id WHERE a.published = 1 AND b.published = 1 AND a.price > 0 AND a.stock > 0 AND a.user_id = ? AND a.id = ?', Db::FETCH_OBJ, [$merchant->id, $item->id]);
					if (!$product) {
						throw new \Exception('Order Anda tidak valid');
					}
					$purchase += min(max($item->quantity, 0), $product->stock) * $product->price;
				}
				foreach ($cart->sale_packages as $item) {
					$salePackage = $this->db->fetchOne("SELECT id, name, price, stock FROM sale_packages WHERE published = '1' AND price > 0 AND stock > 0 AND user_id = ? AND id = ?", Db::FETCH_OBJ, [$merchant->id, $item->id]);
					if (!$salePackage) {
						throw new \Exception('Order Anda tidak valid');
					}
					$purchase += min(max($item->quantity, 0), $salePackage->stock) * $salePackage->price;
				}
				if ($purchase < $merchant->minimum_purchase) {
					throw new \Exception('Order Anda tidak valid!');
				}
				$total += $purchase;
			}
			if ($total < $minimumPurchase) {
				throw new \Exception('Belanja minimal Rp. ' . number_format($minimumPurchase) . ' untuk dapat diproses!');
			}
			$this->_response['status'] = 1;
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function createAction() {
		$deviceToken = $this->_post->device_token ?? null;
		$transaction = null;
		try {
			if (!$this->request->isPost()) {
				throw new \Exception('Request tidak valid!');
			}
			if (!$this->_post->orders) {
				throw new \Exception('Order item kosong!');
			}
			$orders          = [];
			$total           = 0;
			$today           = $this->currentDatetime->format('Y-m-d');
			$coupon          = null;
			$discount        = 0;
			$minimumPurchase = Setting::findFirstByName('minimum_purchase')->value;
			try {
				$deliveryDate = new DateTime($this->_post->delivery->date, $this->currentDatetime->getTimezone());
			} catch (\Exception) {
				throw new \Exception('Order Anda tidak valid!');
			}
			if (!filter_var($this->_post->delivery->hour, FILTER_VALIDATE_INT)) {
				throw new \Exception('Order Anda tidak valid!');
			}
			if ($deviceToken) {
				if (strlen($deviceToken) === 36 && !$this->_currentUser->deviceToken) {
					$device = Device::findFirstByToken($deviceToken);
					if (!$device) {
						$device            = new Device;
						$device->token     = $deviceToken;
						$device->userId    = $this->_currentUser->id;
						$device->createdBy = $this->_currentUser->id;
						$device->create();
					} else if ($device->userId != $this->_currentUser->id) {
						$device->userId    = $this->_currentUser->id;
						$device->updatedBy = $this->_currentUser->id;
						$device->update();
					}
				} else if ($deviceToken != $this->_currentUser->deviceToken) {
					$oldOwner = User::findFirst(['id != ?0 AND deviceToken = ?1', 'bind' => [$this->_currentUser->id, $deviceToken]]);
					if ($oldOwner) {
						$oldOwner->assign(['deviceToken' => null])->update();
					}
					$this->_currentUser->assign(['deviceToken' => $deviceToken])->update();
					$this->_currentUser->getDevices()->delete();
				}
			}
			$deliveryDate->setTime($this->_post->delivery->hour, 0, 0);
			if (property_exists($this->_post, 'coupon_code') && $this->_post->coupon_code) {
				$params = [<<<QUERY
					SELECT
						a.id,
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
						LEFT JOIN orders b ON a.id = b.coupon_id AND b.status != '1' AND b.buyer_id = ?
						LEFT JOIN orders c ON a.id = c.coupon_id AND c.status != '1'
						LEFT JOIN releases d ON a.release_id = d.id
					WHERE
						a.status = '1' AND
						a.effective_date <= ? AND
						a.expiry_date > ? AND
						a.code = ?
					GROUP BY a.id, d.version
QUERY
					,
					$this->_currentUser->id,
					$today,
					$today,
					$this->_post->coupon_code,
				];
				$coupon = $this->db->fetchOne(array_shift($params), Db::FETCH_OBJ, $params);
				if (!$coupon) {
					throw new \Exception('Order Anda tidak valid!');
				} else if ($coupon->maximum_usage && $coupon->total_usage >= $coupon->maximum_usage) {
					throw new \Exception('Pemakaian voucher udah melebihi batas maksimal!');
				} else if ($coupon->minimum_version && (!$this->_post->app_version || !Release::findFirst(['userType = ?0 AND version = ?1', 'bind' => ['buyer', $this->_post->app_version]]) || $this->_post->app_version < $coupon->minimum_version)) {
					throw new \Exception('Voucher berlaku untuk versi minimal ' . $coupon->minimum_version . '! Silahkan upgrade aplikasi Anda.');
				} else if (!$coupon->multiple_use && $coupon->personal_usage >= 1) {
					throw new \Exception('Voucher cuma berlaku untuk sekali pemakaian!');
				}
			}
			foreach ($this->_post->orders as $cart) {
				$params = [<<<QUERY
					SELECT
						a.id,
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
					, Role::MERCHANT, $cart->merchant_id, $this->_currentUser->village->id];
				$merchant = $this->db->fetchOne(array_shift($params), Db::FETCH_OBJ, $params);
				if (!$merchant) {
					throw new \Exception('Order Anda tidak valid!');
				}
				$order                      = new Order;
				$orderProducts              = [];
				$order->merchantId          = $merchant->id;
				$order->name                = $this->_post->delivery->name;
				$order->mobilePhone         = $this->_currentUser->mobilePhone;
				$order->address             = $this->_post->delivery->address;
				$order->villageId           = $this->_currentUser->villageId;
				$order->subdistrictId       = $this->_currentUser->subdistrictId;
				$order->originalBill        = 0;
				$order->scheduledDelivery   = $deliveryDate->format('Y-m-d H:i:s');
				$order->note                = property_exists($cart, 'note') ? $cart->note : null;
				$order->buyerId             = $this->_currentUser->id;
				$order->createdBy           = $this->_currentUser->id;
				$transaction              ??= $this->transactionManager->get();
				$order->setTransaction($transaction);
				foreach ($cart->products as $item) {
					$product = $this->db->fetchOne('SELECT b.id, b.name, b.stock_unit, a.price, a.stock FROM user_product a JOIN products b ON a.product_id = b.id WHERE a.published = 1 AND b.published = 1 AND a.price > 0 AND a.stock > 0 AND a.user_id = ? AND a.id = ?', Db::FETCH_OBJ, [$merchant->id, $item->id]);
					if (!$product) {
						throw new \Exception('Order Anda tidak valid');
					}
					$orderProduct             = new OrderProduct;
					$orderProduct->productId  = $product->id;
					$orderProduct->name       = $product->name;
					$orderProduct->price      = $product->price;
					$orderProduct->stockUnit  = $product->stock_unit;
					$orderProduct->quantity   = min(max($item->quantity, 0), $product->stock);
					$orderProduct->createdBy  = $this->_currentUser->id;
					$order->originalBill     += $orderProduct->quantity * $product->price;
					$orderProducts[]          = $orderProduct;
				}
				foreach ($cart->sale_packages as $item) {
					$salePackage = $this->db->fetchOne("SELECT id, name, price, stock FROM sale_packages WHERE published = '1' AND price > 0 AND stock > 0 AND user_id = ? AND id = ?", Db::FETCH_OBJ, [$merchant->id, $item->id]);
					if (!$salePackage) {
						throw new \Exception('Order Anda tidak valid');
					}
					$orderProduct                 = new OrderProduct;
					$orderProduct->salePackageId  = $salePackage->id;
					$orderProduct->name           = $salePackage->name;
					$orderProduct->price          = $salePackage->price;
					$orderProduct->stockUnit      = '1 Paket';
					$orderProduct->quantity       = min(max($item->quantity, 0), $salePackage->stock);
					$orderProduct->createdBy      = $this->_currentUser->id;
					$order->originalBill         += $orderProduct->quantity * $salePackage->price;
					$orderProducts[]              = $orderProduct;
				}
				if ($order->originalBill < $merchant->minimum_purchase || !$orderProducts) {
					throw new \Exception('Order Anda tidak valid!');
				}
				$order->finalBill     = $order->originalBill;
				$order->discount      = 0;
				$order->shippingCost  = $merchant->shipping_cost;
				$order->orderProducts = $orderProducts;
				if (!$order->validation()) {
					throw new \Exception('Order Anda tidak valid!');
				}
				$total    += $order->finalBill;
				$orders[]  = $order;
			}
			if ($total < $minimumPurchase) {
				throw new \Exception('Belanja minimal Rp. ' . number_format($minimumPurchase) . ' untuk dapat diproses!');
			}
			if ($coupon) {
				if ($total < $coupon->minimum_purchase) {
					throw new \Exception('Order Anda tidak valid!');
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
					throw new \Exception('Order Anda tidak valid!');
				}
			}
			$params = [];
			if ($this->_currentUser->name != $this->_post->delivery->name) {
				$params['name'] = $this->_post->delivery->name;
			}
			if (!$this->_currentUser->address || $this->_currentUser->address != $this->_post->delivery->address) {
				$params['address'] = $this->_post->delivery->address;
			}
			if ($params) {
				$params['updatedBy'] = $this->_currentUser->id;
				$this->_currentUser->assign($params)->update();
			}
			// the orders were saved in one transaction; without a commit it is rolled back when the request ends
			$transaction?->commit();
			$this->_response['status'] = 1;
			throw new \Exception('Terima kasih, order Anda segera kami proses.');
		} catch (\Exception $e) {
			if ($transaction?->isValid()) {
				$transaction->rollback();
			}
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function showAction($id) {
		try {
			$order = $this->_currentUser->getRelated('buyerOrders', ['Application\Models\Order.id = ?0 OR Application\Models\Order.code = ?1', 'bind' => [$id, $id]])->getFirst();
			if (!$order) {
				throw new \Exception('Pesanan tidak ditemukan!');
			}
			$items    = [];
			$village  = Village::findFirst($order->villageId);
			$merchant = $order->merchant;
			foreach ($order->getRelated('orderProducts', ['parentId IS NULL']) as $item) {
				$items[$item->id] = [
					'name'       => $item->name,
					'stock_unit' => $item->stockUnit,
					'unit_price' => $item->price,
					'quantity'   => $item->quantity,
				];
			}
			$scheduledDelivery = new DateTime($order->scheduledDelivery, $this->currentDatetime->getTimezone());
			$payload           = [
				'code'          => $order->code,
				'status'        => $order->status,
				'name'          => $order->name,
				'mobile_phone'  => $order->mobilePhone,
				'address'       => $order->address,
				'village'       => $village->name,
				'subdistrict'   => $village->subdistrict->name,
				'city'          => $village->subdistrict->city->name,
				'province'      => $village->subdistrict->city->province->name,
				'final_bill'    => $order->finalBill,
				'discount'      => $order->discount,
				'original_bill' => $order->originalBill,
				'shipping_cost' => $order->shippingCost,
				'delivery'      => [
					'status' => OrderStatus::deliveryLabelOf($order->status),
					'day'    => $this->_dateFormatter->format($scheduledDelivery),
					'hour'   => $scheduledDelivery->format('G'),
				],
				'note'     => $order->note,
				'items'    => $items,
				'merchant' => [
					'company' => $merchant->company,
					'address' => $merchant->address,
				],
			];
			if ($order->status == -1) {
				$payload['cancellation_reason'] = $order->cancellationReason;
			}
			$this->_response['status']                          = 1;
			$this->_response['data']['order']                   = $payload;
			$this->_response['data']['total_new_notifications'] = $this->_currentUser->totalNewNotifications();
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}