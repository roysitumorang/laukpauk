<?php

namespace Application\Frontend\Controllers;

use Application\Models\Coupon;
use DateTime;
use IntlDateFormatter;
use Phalcon\Paginator\Adapter\QueryBuilder;

class CouponsController extends ControllerBase {
	private $_dateFormatter;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu     = $this->_menu('Products');
		$this->_dateFormatter = new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->currentDatetime->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'EEEE, d MMMM yyyy'
		);
	}

	function indexAction() {
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset        = ($currentPage - 1) * $limit;
		$keyword       = $this->request->get('keyword', 'string');
		$currentStatus = filter_var($this->request->get('status'), FILTER_VALIDATE_INT);
		$conditions    = ['userId = :user_id:', 'bind' => ['user_id' => $this->currentUser->id], 'order' => 'id DESC'];
		if ($keyword) {
			$conditions[0]              .= ' AND code ILIKE :code:';
			$conditions['bind']['code']  = "%{$keyword}%";
		}
		if ($currentStatus) {
			$conditions[0]                .= ' AND status = :status:';
			$conditions['bind']['status']  = $currentStatus;
		}
		$paginator = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder($conditions)->from(Coupon::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page    = $paginator->paginate();
		$pages   = $this->_setPaginationRange($page);
		$coupons = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('multipleUse', Coupon::USAGE_TYPES[$item->multipleUse]);
			$item->writeAttribute('effectiveDateStart', $this->_dateFormatter->format(new DateTime($item->effectiveDate, $this->currentDatetime->getTimezone())));
			$item->writeAttribute('effectiveDateEnd', $this->_dateFormatter->format(new DateTime($item->expiryDate, $this->currentDatetime->getTimezone())->modify('-1 day')));
			$coupons[] = $item;
		}
		$this->view->coupons       = $coupons;
		$this->view->page          = $page;
		$this->view->pages         = $pages;
		$this->view->status        = Coupon::STATUS;
		$this->view->keyword       = $keyword;
		$this->view->currentStatus = $currentStatus;
	}

	function showAction($id) {
		$coupon = Coupon::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $id]]);
		if (!$coupon) {
			$this->flashSession->error('Kupon tidak ditemukan.');
			return $this->response->redirect('/coupons');
		}
		$coupon->effectiveDateStart = $this->_dateFormatter->format(new DateTime($coupon->effectiveDate, $this->currentDatetime->getTimezone()));
		$coupon->effectiveDateEnd   = $this->_dateFormatter->format(new DateTime($coupon->expiryDate, $this->currentDatetime->getTimezone())->modify('-1 day'));
		$coupon->usageType          = Coupon::USAGE_TYPES[$coupon->multipleUse];
		$this->view->coupon         = $coupon;
	}

	function createAction() {
		$coupon = new Coupon;
		if ($this->request->isPost()) {
			$this->_setModelAttributes($coupon);
			if ($coupon->validation() && $coupon->create()) {
				$this->flashSession->success('Penambahan kupon berhasil.');
				return $this->response->redirect('/coupons');
			}
			$this->flashSession->error('Penambahan kupon tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($coupon->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareForm($coupon);
	}

	function updateAction($id) {
		$coupon = Coupon::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $id]]);
		if (!$coupon) {
			$this->flashSession->error('Kupon tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'coupons', 'action' => 'index']);
		}
		if ($this->request->isPost()) {
			$this->_setModelAttributes($coupon);
			if ($coupon->validation() && $coupon->update()) {
				$this->flashSession->success('Update kupon berhasil.');
				return $this->response->redirect('/coupons');
			}
			$this->flashSession->error('Penambahan kupon tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($coupon->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareForm($coupon);
	}

	private function _prepareForm(Coupon &$coupon) {
		$this->view->coupon        = $coupon;
		$this->view->discountTypes = Coupon::DISCOUNT_TYPES;
		$this->view->status        = Coupon::STATUS;
		$this->view->usageTypes    = Coupon::USAGE_TYPES;
	}

	private function _setModelAttributes(Coupon &$coupon) {
		if (!$coupon->id) {
			$coupon->userId = $this->currentUser->id;
			$coupon->code   = $this->request->getPost('code');
		}
		$coupon->assign([
			'priceDiscount'   => $this->request->getPost('price_discount'),
			'discountType'    => $this->request->getPost('discount_type'),
			'effectiveDate'   => $this->request->getPost('effective_date'),
			'expiryDate'      => $this->request->getPost('expiry_date'),
			'minimumPurchase' => $this->request->getPost('minimum_purchase'),
			'status'          => $this->request->getPost('status'),
			'multipleUse'     => $this->request->getPost('multiple_use'),
			'description'     => $this->request->getPost('description'),
		]);
	}
}
