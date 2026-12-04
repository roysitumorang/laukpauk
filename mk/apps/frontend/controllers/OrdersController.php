<?php

namespace Application\Frontend\Controllers;

use Application\Models\Order;
use Application\Models\Village;
use DateTimeImmutable;
use Exception;
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class OrdersController extends ControllerBase {
	function indexAction() {
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset        = ($currentPage - 1) * $limit;
		$conditions    = ["merchantId = {$this->currentUser->id}"];
		$from          = null;
		$to            = null;
		$status        = Order::STATUS;
		$currentStatus = filter_var($this->dispatcher->getParam('status'), FILTER_VALIDATE_INT);
		if ($date = $this->dispatcher->getParam('from')) {
			try {
				$from         = new DateTimeImmutable($date)->format('Y-m-d');
				$conditions[] = "DATE(createdAt) >= '{$from}'";
			} catch (Exception) {
				$from = null;
			}
		}
		if ($date = $this->dispatcher->getParam('to')) {
			try {
				$to           = new DateTimeImmutable($date)->format('Y-m-d');
				$conditions[] = "DATE(createdAt) <= '{$to}'";
			} catch (Exception) {
				$to = null;
			}
		}
		if ($code = $this->dispatcher->getParam('code', 'int')) {
			$conditions[] = "code = '{$code}'";
		}
		if (is_int($currentStatus) && array_key_exists($currentStatus, $status)) {
			$conditions[] = "status = {$currentStatus}";
		}
		// every value above is an int or a reformatted date, so it is safe to inline
		$where     = implode(' AND ', $conditions);
		$paginator = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder([$where, 'order' => 'id DESC'])->from(Order::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page   = $paginator->paginate();
		$pages  = $this->_setPaginationRange($page);
		$orders = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$orders[] = $item;
		}
		$this->view->menu           = $this->_menu('Order');
		$this->view->orders         = $orders;
		$this->view->pages          = $pages;
		$this->view->page           = $page;
		$this->view->from           = $from;
		$this->view->to             = $to;
		$this->view->status         = $status;
		$this->view->currentStatus  = $currentStatus;
		$this->view->code           = $code;
		$this->view->totalFinalBill = Order::sum(['column' => 'finalBill', 'conditions' => $where]) ?? 0;
		$this->view->totalAdminFee  = Order::sum(['column' => 'adminFee', 'conditions' => $where]) ?? 0;
		// summary boxes cover this merchant's orders only
		$merchant                         = [$this->currentUser->id];
		$this->view->totalOrders          = $this->db->fetchColumn('SELECT COUNT(1) FROM orders WHERE merchant_id = ?', $merchant);
		$this->view->pendingOrders        = $this->db->fetchOne('SELECT COUNT(1) AS total, COALESCE(SUM(final_bill), 0) AS bill FROM orders WHERE merchant_id = ? AND status = 0', Db::FETCH_ASSOC, $merchant);
		$this->view->completedOrders      = $this->db->fetchOne('SELECT COUNT(1) AS total, COALESCE(SUM(final_bill), 0) AS bill FROM orders WHERE merchant_id = ? AND status = 1', Db::FETCH_ASSOC, $merchant);
		$this->view->totalCancelledOrders = $this->db->fetchColumn('SELECT COUNT(1) FROM orders WHERE merchant_id = ? AND status = -1', $merchant);
	}

	function showAction($id) {
		if (!$order = Order::findFirst(['merchantId = ?0 AND (code = ?1 OR id = ?2)', 'bind' => [$this->currentUser->id, $id, $id]])) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		$order->writeAttribute('status', Order::STATUS[$order->status]);
		$this->view->order   = $order;
		$this->view->village = Village::findFirst($order->villageId);
		$this->view->menu    = $this->_menu('Order');
	}

	function completeAction($id) {
		if (!$this->request->isPost() || !($order = Order::findFirst(['merchantId = ?0 AND status = 0 AND (code = ?1 OR id = ?2)', 'bind' => [$this->currentUser->id, $id, $id]]))) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		$order->complete();
		$this->flashSession->success('Order #' . $order->code . ' telah selesai');
		return $this->response->redirect("/orders/{$order->id}");
	}

	function cancelAction($id) {
		if (!$this->request->isPost() || !($order = Order::findFirst(['merchantId = ?0 AND status = 0 AND (code = ?1 OR id = ?2)', 'bind' => [$this->currentUser->id, $id, $id]]))) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		if ($order->cancel($this->request->getPost('cancellation_reason'))) {
			$this->flashSession->success('Order #' . $order->code . ' telah dicancel');
		}
		foreach ($order->getMessages() as $error) {
			$this->flashSession->error($error);
		}
		return $this->response->redirect("/orders/{$order->id}");
	}

	function printAction($id) {
		if (!$this->request->isPost() || !($order = Order::findFirst(['merchantId = ?0 AND status = 1 AND (code = ?1 OR id = ?2)', 'bind' => [$this->currentUser->id, $id, $id]]))) {
			$this->flashSession->error('Order tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'orders', 'action' => 'index']);
		}
		$this->view->order = $order;
	}
}