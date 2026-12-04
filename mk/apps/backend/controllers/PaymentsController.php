<?php

namespace Application\Backend\Controllers;

use Application\Models\Payment;
use DateTime;
use IntlDateFormatter;
use Phalcon\Paginator\Adapter\QueryBuilder;

class PaymentsController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Products');
	}

	function indexAction() {
		$datetimeFormatter = new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->currentDatetime->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'd MMM yyyy HH.mm'
		);
		$allStatus     = array_keys(Payment::STATUS);
		$currentStatus = $this->dispatcher->getParam('status', 'int');
		$keyword       = $this->dispatcher->getParam('keyword');
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset        = ($currentPage - 1) * $limit;
		$params        = ['1 = 1', 'bind' => [], 'order' => 'id DESC'];
		if (is_int($currentStatus) && in_array($currentStatus, $allStatus)) {
			$params[0] .= " AND status = {$currentStatus}";
		}
		if ($keyword) {
			$searchQuery  = "%{$keyword}%";
			$params[0]   .= ' AND (code ILIKE ?0 OR EXISTS(SELECT 1 FROM Application\Models\User WHERE userId = Application\Models\User.id AND Application\Models\User.company ILIKE ?1))';
			for ($i = 0; $i < 2; $i++) {
				$params['bind'][] = $searchQuery;
			}
		}
		$paginator = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder($params)->from(Payment::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page     = $paginator->paginate();
		$pages    = $this->_setPaginationRange($page);
		$payments = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('createdAt', $datetimeFormatter->format(new DateTime($item->createdAt, $this->currentDatetime->getTimezone())));
			$payments[] = $item;
		}
		$this->view->payments              = $payments;
		$this->view->page                  = $page;
		$this->view->pages                 = $pages;
		$this->view->allStatus             = Payment::STATUS;
		$this->view->currentStatus         = $currentStatus;
		$this->view->keyword               = $keyword;
		$this->view->totalPayments         = Payment::count();
		$this->view->totalPendingPayments  = Payment::count('status = 0');
		$this->view->totalApprovedPayments = Payment::count('status = 1');
		$this->view->totalRejectedPayments = Payment::count('status = -1');
		$this->view->next                  = '/admin/payments/index' . ($currentStatus ? '/status:' . $currentStatus : '') . ($keyword ? '/keyword:' . $keyword : '') . ($currentPage > 1 ? '/page:' . $currentPage : '');
	}

	function approveAction($id) {
		if ($this->request->isPost()) {
			if (!$payment = Payment::findFirst(['id = ?0 AND status = 0', 'bind' => [$id]])) {
				$this->flashSession->error('Data tidak ditemukan.');
			} else {
				$payment->approve();
				$this->flashSession->success('Pembayaran telah diterima');
			}
		}
		return $this->response->redirect($this->request->getPost('next'));
	}

	function rejectAction($id) {
		if ($this->request->isPost()) {
			if (!$payment = Payment::findFirst(['id = ?0 AND status = 0', 'bind' => [$id]])) {
				$this->flashSession->error('Data tidak ditemukan.');
			} else {
				$payment->reject();
				$this->flashSession->success('Pembayaran telah ditolak');
			}
		}
		return $this->response->redirect($this->request->getPost('next'));
	}
}