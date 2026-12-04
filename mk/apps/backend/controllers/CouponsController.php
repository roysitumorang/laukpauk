<?php

namespace Application\Backend\Controllers;

use Application\Models\{Coupon, Order, Release};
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
			'd MMMM yyyy'
		);
	}

	function indexAction() {
		$coupons       = [];
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int', 1);
		$offset        = ($currentPage - 1) * $limit;
		$keyword       = $this->dispatcher->getParam('keyword', 'string');
		$currentStatus = $this->dispatcher->getParam('status', 'int');
		$builder       = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.code',
				'a.effectiveDate',
				'a.expiryDate',
				'a.priceDiscount',
				'a.discountType',
				'a.status',
				'a.multipleUse',
				'a.minimumPurchase',
				'a.releaseId',
				'a.maximumUsage',
				'minimumVersion' => "STRING_AGG(DISTINCT b.version, '')",
				'totalUsage'     => 'SUM(c.discount) / a.priceDiscount',
			])
			->from(['a' => Coupon::class])
			->leftJoin(Release::class, 'a.releaseId = b.id', 'b')
			->leftJoin(Order::class, 'a.id = c.couponId AND c.status = 1', 'c')
			->groupBy('a.id')
			->orderBy('a.id DESC');
		if ($keyword) {
			$builder->andWhere('a.code ILIKE :code:', ['code' => "%{$keyword}%"]);
		}
		if (ctype_digit((string) $currentStatus)) {
			$builder->andWhere("a.status = :status:", ['status' => $currentStatus]);
		}
		$pagination = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('multipleUse', Coupon::USAGE_TYPES[$item->multipleUse]);
			$item->writeAttribute('effectiveDateStart', $this->_dateFormatter->format(new DateTime($item->effectiveDate, $this->currentDatetime->getTimezone())));
			$item->writeAttribute('effectiveDateEnd', $this->_dateFormatter->format(new DateTime($item->expiryDate, $this->currentDatetime->getTimezone())->modify('-1 day')));
			$coupons[] = $item;
		}
		$this->view->setVars([
			'coupons'       => $coupons,
			'pagination'    => $pagination,
			'pages'         => $this->_setPaginationRange($pagination),
			'couponStatus'  => Coupon::STATUS,
			'keyword'       => $keyword,
			'currentStatus' => $currentStatus,
			'currentDate'   => $this->currentDatetime->format('Y-m-d'),
		]);
	}

	function showAction($id) {
		if (!$coupon = Coupon::findFirst($id)) {
			$this->flashSession->error('Kupon tidak ditemukan.');
			return $this->response->redirect('/admin/coupons');
		}
		$coupon->effectiveDateStart = $this->_dateFormatter->format(new DateTime($coupon->effectiveDate, $this->currentDatetime->getTimezone()));
		$coupon->effectiveDateEnd   = $this->_dateFormatter->format(new DateTime($coupon->expiryDate, $this->currentDatetime->getTimezone())->modify('-1 day'));
		$coupon->usageType          = Coupon::USAGE_TYPES[$coupon->multipleUse];
		$this->view->coupon         = $coupon;
	}

	function createAction() {
		$coupon = new Coupon;
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($coupon);
			if ($coupon->validation() && $coupon->create()) {
				$this->flashSession->success('Penambahan kupon berhasil.');
				return $this->response->redirect('/admin/coupons');
			}
			$this->flashSession->error('Penambahan kupon tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($coupon->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareForm($coupon);
	}

	function updateAction($id) {
		if (!$coupon = Coupon::findFirst($id)) {
			$this->flashSession->error('Kupon tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'coupons', 'action' => 'index']);
		}
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($coupon);
			if ($coupon->validation() && $coupon->update()) {
				$this->flashSession->success('Update kupon berhasil.');
				return $this->response->redirect('/admin/coupons');
			}
			$this->flashSession->error('Penambahan kupon tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($coupon->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareForm($coupon);
	}

	function toggleStatusAction($id) {
		$keyword = $this->dispatcher->getParam('keyword');
		$status  = $this->dispatcher->getParam('status', 'int');
		$page    = $this->dispatcher->getParam('page', 'int', 1);
		if (!$this->request->isPost() || !($coupon = Coupon::findFirst(['id = ?0 AND expiryDate > ?1', 'bind' => [$id, $this->currentDatetime->format('Y-m-d')]]))) {
			$this->flashSession->error('Kupon tidak ditemukan.');
		} else {
			$coupon->assign(['status' => $coupon->status ? 0 : 1])->update();
		}
		return $this->response->redirect("/admin/coupons/index" . ($keyword ? "/keyword:{$keyword}" : '') . ($status ? "/status:{$status}" : '') . ($page > 1 ? "/page:{$page}" : ''));
	}

	private function _prepareForm(Coupon &$coupon) {
		$this->view->setVars([
			'coupon'        => $coupon,
			'discountTypes' => Coupon::DISCOUNT_TYPES,
			'couponStatus'  => Coupon::STATUS,
			'usageTypes'    => Coupon::USAGE_TYPES,
			'releases'      => Release::find(["userType = 'buyer'", 'columns' => 'id, version', 'order' => 'version DESC']),
		]);
	}

	private function _assignModelAttributes(Coupon &$coupon) {
		if (!$coupon->id) {
			$coupon->code = $this->request->getPost('code');
		}
		$coupon->assignColumns($this->request->getPost(), [
			'priceDiscount',
			'discountType',
			'effectiveDate',
			'expiryDate',
			'minimumPurchase',
			'status',
			'multipleUse',
			'releaseId',
			'maximumUsage',
			'description',
		]);
	}
}
