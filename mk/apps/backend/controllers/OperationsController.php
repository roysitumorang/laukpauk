<?php

namespace Application\Backend\Controllers;

use Application\Models\{Role, User};
use Phalcon\Paginator\Adapter\QueryBuilder;

class OperationsController extends ControllerBase {
	function indexAction() {
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int', 1);
		$offset        = ($currentPage - 1) * $limit;
		$searchQuery   = $this->dispatcher->getParam('keyword', 'string');
		$businessHours = [];
		$merchants     = [];
		$conditions    = [
			'status = 1 AND roleId = ?0',
			'bind'  => [Role::MERCHANT],
			'order' => 'company',
		];
		if ($searchQuery) {
			$keywords = preg_split('/\s/', $searchQuery, -1, PREG_SPLIT_NO_EMPTY);
			foreach ($keywords as $i => $keyword) {
				$conditions[0]        .= ' AND company ILIKE ?' . ($i + 1);
				$conditions['bind'][]  = "%{$keyword}%";
			}
		}
		$paginator = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder($conditions)->from(User::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$merchants[] = $item;
		}
		foreach (range(User::BUSINESS_HOURS['opening'], User::BUSINESS_HOURS['closing']) as $hour) {
			$businessHours[$hour] = ($hour < 10 ? '0' . $hour : $hour) . ':00';
		}
		$this->view->setVars([
			'menu'          => $this->_menu('Products'),
			'page'          => $page,
			'pages'         => $pages,
			'keyword'       => $searchQuery,
			'merchants'     => $merchants,
			'businessHours' => $businessHours,
		]);
	}

	function updateAction() {
		if ($this->request->isPost() && ($merchants = $this->request->getPost('merchants'))) {
			$users = User::find(['status = 1 AND roleId = ?0 AND id IN({ids:array})', 'bind' => [Role::MERCHANT, 'ids' => array_keys($merchants)], 'limit' => $this->config->perPage]);
			foreach ($users as $user) {
				$operation = $merchants[$user->id];
				$user->assignColumns($operation, [
					'businessOpeningHour',
					'businessClosingHour',
					'deliveryHours',
					'minimumPurchase',
					'address',
				]);
				$user->setOpenOnSunday($operation['open_on_sunday']);
				$user->setOpenOnMonday($operation['open_on_monday']);
				$user->setOpenOnTuesday($operation['open_on_tuesday']);
				$user->setOpenOnWednesday($operation['open_on_wednesday']);
				$user->setOpenOnThursday($operation['open_on_thursday']);
				$user->setOpenOnFriday($operation['open_on_friday']);
				$user->setOpenOnSaturday($operation['open_on_saturday']);
				$user->update();
			}
			$this->flashSession->success('Update hari jam operasional berhasil.');
		}
		$this->dispatcher->forward(['action' => 'index']);
	}

	function updateAllAction() {
		if ($this->request->isPost()) {
			$this->db->begin();
			if ($this->db->execute('UPDATE users SET open_on_sunday = ?, open_on_monday = ?, open_on_tuesday = ?, open_on_wednesday = ?, open_on_thursday = ?, open_on_friday = ?, open_on_saturday = ? WHERE status = 1 AND role_id = ?', [
				$this->request->getPost('open_on_sunday', 'int') ? 1 : 0,
				$this->request->getPost('open_on_monday', 'int') ? 1 : 0,
				$this->request->getPost('open_on_tuesday', 'int') ? 1 : 0,
				$this->request->getPost('open_on_wednesday', 'int') ? 1 : 0,
				$this->request->getPost('open_on_thursday', 'int') ? 1 : 0,
				$this->request->getPost('open_on_friday', 'int') ? 1 : 0,
				$this->request->getPost('open_on_saturday', 'int') ? 1 : 0,
				Role::MERCHANT,
			])) {
				$this->flashSession->success('Update hari operasional untuk semua Merchant berhasil.');
				$this->db->commit();
			} else {
				$this->flashSession->error('Update hari operasional untuk semua Merchant tidak berhasil.');
				$this->db->rollback();
			}
		}
		$this->dispatcher->forward(['action' => 'index']);
	}
}