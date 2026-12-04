<?php

namespace Application\Api\V3\Merchant;

use Application\Models\Enum\OrderStatus;
use Application\Models\Village;
use DateTime;
use Exception;
use Phalcon\Db\Enum as Db;
use stdClass;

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
				a.scheduled_delivery
			FROM
				orders a
				JOIN users b ON a.merchant_id = b.id
			WHERE a.merchant_id = {$this->currentUser->id}
			ORDER BY a.id DESC
			LIMIT {$limit} OFFSET {$offset}
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($order = $result->fetch()) {
			$schedule        = new DateTime($order->scheduled_delivery, $this->currentDatetime->getTimezone());
			$order->delivery = new stdClass;
			if ($order->status == 1) {
				$order->delivery->status = 'Selesai';
			} else if ($order->status == -1) {
				$order->delivery->status = 'Dibatalkan';
			} else {
				$order->delivery->status = 'Sedang Diproses';
			}
			$order->delivery->day  = $this->dateFormatter->format($schedule);
			$order->delivery->hour = $schedule->format('G');
			unset($order->status);
			$orders[] = $order;
		}
		$this->_response['status']         = 1;
		$this->_response['data']['orders'] = $orders;
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function completeAction($id) {
		try {
			if (!$this->request->isPost()) {
				throw new Exception('Request tidak valid!');
			}
			$order = $this->currentUser->getRelated('merchantOrders', [
				'status = 0 AND (id = ?0 OR code = ?1)',
				'bind' => [$id, $id],
			])->getFirst();
			if (!$order) {
				throw new Exception('Pesanan tidak ditemukan!');
			}
			$order->complete();
			$this->_response['status'] = 1;
			throw new Exception("Pesanan #{$order->code} telah selesai, terima kasih.");
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function cancelAction($id) {
		try {
			if (!$this->request->isPost()) {
				throw new Exception('Request tidak valid!');
			}
			if (!$this->post->cancellation_reason) {
				throw new Exception('Alasan pembatalan harus diisi.');
			}
			$order = $this->currentUser->getRelated('merchantOrders', [
				'status = 0 AND (id = ?0 OR code = ?1)',
				'bind' => [$id, $id],
			])->getFirst();
			if (!$order) {
				throw new Exception('Pesanan tidak ditemukan!');
			}
			$order->cancel($this->post->cancellation_reason);
			$this->_response['status'] = 1;
			throw new Exception("Pesanan #{$order->code} berhasil dibatalkan!");
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function showAction($id) {
		$order = $this->currentUser->getRelated('merchantOrders', ['Application\Models\Order.id = ?0 OR Application\Models\Order.code = ?1', 'bind' => [$id, $id]])->getFirst();
		if (!$order) {
			$this->_response['message'] = 'Pesanan tidak ditemukan!';
		} else {
			$items   = [];
			$village = Village::findFirst($order->villageId);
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
					'day'    => $this->dateFormatter->format($scheduledDelivery),
					'hour'   => $scheduledDelivery->format('G'),
				],
				'note'  => $order->note,
				'items' => $items,
			];
			if ($order->status == -1) {
				$payload['cancellation_reason'] = $order->cancellationReason;
			}
			$this->_response['status']        = 1;
			$this->_response['data']['order'] = $payload;
		}
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}