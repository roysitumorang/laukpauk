<?php

namespace Application\Backend\Controllers;

use Application\Models\{Role, SalePackage, User};
use Ds\Vector;
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class SalePackagesController extends ControllerBase {
	private $_user;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		if (!($userId = $this->dispatcher->getParam('user_id', 'int')) ||
			!($this->_user = User::findFirst(['id = ?0 AND roleId = ?1', 'bind' => [$userId, Role::MERCHANT]]))) {
			$this->flashSession->error('Member tidak ditemukan!');
			$this->response->redirect('/admin/users');
			$this->response->sendHeaders();
		}
		$this->view->user = $this->_user;
		$this->view->menu = $this->_menu('Members');
	}

	function indexAction() {
		$limit        = $this->config->perPage;
		$currentPage  = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset       = ($currentPage - 1) * $limit;
		$salePackages = [];
		$searchQuery  = $this->dispatcher->getParam('keyword', 'string') ?: null;
		$conditions   = ['', 'bind' => []];
		if ($searchQuery) {
			$keywords = preg_split('/ /', $searchQuery, -1, PREG_SPLIT_NO_EMPTY);
			foreach ($keywords as $i => $keyword) {
				$conditions[0]        .= ($i ? ' AND ' : '') . 'name ILIKE ?' . $i;
				$conditions['bind'][]  = "%{$keyword}%";
			}
		}
		$paginator = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['userId = ?0', 'bind' => [$this->_user->id]])->from(SalePackage::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$salePackages[] = $item;
		}
		$this->view->pages        = $pages;
		$this->view->page         = $page;
		$this->view->salePackages = $salePackages;
		$this->view->keyword      = $searchQuery;
		$this->view->next         = $this->request->getServer('REQUEST_URI');
	}

	function createAction() {
		$salePackage         = new SalePackage;
		$salePackage->userId = $this->_user->id;
		if ($this->request->isPost()) {
			$salePackage->assignColumns($this->request->getPost(), ['name', 'price', 'stock']);
			$salePackage->setPublished(0);
			$salePackage->setNewPicture($_FILES['new_picture']);
			if ($salePackage->validation() && $salePackage->create()) {
				$this->flashSession->success('Penambahan paket belanja berhasil!');
				return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages/{$salePackage->id}/update");
			}
			foreach ($salePackage->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepare($salePackage);
	}

	function updateAction($id) {
		$salePackage = $this->_user->getRelated('salePackages', ['id = ?0', 'bind' => [$id]])->getFirst();
		if (!$salePackage) {
			$this->flashSession->error('Paket belanja tidak ditemukan!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages");
		}
		if ($this->request->isPost()) {
			$salePackage->assignColumns($this->request->getPost(), ['name', 'price', 'stock']);
			$salePackage->setNewPicture($_FILES['new_picture']);
			if ($salePackage->validation() && $salePackage->update()) {
				$this->flashSession->success('Update paket belanja berhasil!');
				return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages/{$salePackage->id}/update");
			}
			foreach ($salePackage->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepare($salePackage);
	}

	function toggleStatusAction($id) {
		$salePackage = $this->_user->getRelated('salePackages', ['id = ?0', 'bind' => [$id]])->getFirst();
		if (!$salePackage) {
			$this->flashSession->error('Paket belanja tidak ditemukan!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages");
		}
		$salePackage->assign(['published' => $salePackage->published ? 0 : 1])->update();
		return $this->response->redirect($this->request->get('next'));
	}

	function deletePictureAction($id) {
		$salePackage = $this->_user->getRelated('salePackages', ['id = ?0 AND picture IS NOT NULL', 'bind' => [$id]])->getFirst();
		if (!$salePackage) {
			$this->flashSession->error('Paket belanja tidak ditemukan!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages");
		}
		$salePackage->deletePicture();
		return $this->response->redirect("/admin/users/{$this->_user->id}/sale_packages/{$salePackage->id}/update");
	}

	private function _prepare(?SalePackage $salePackage = null) {
		$existingProducts = new Vector;
		$newProducts      = new Vector;
		$newProduct       = $this->request->getPost('new_product') ?: [];
		$quantities       = range(1, 10);
		if ($salePackage->id) {
			$result = $this->db->query(<<<QUERY
				SELECT
					a.id,
					c.name,
					c.stock_unit,
					b.price,
					b.published,
					a.quantity
				FROM
					sale_package_product a
					JOIN user_product b ON a.user_product_id = b.id
					JOIN products c ON b.product_id = c.id
				WHERE
					a.sale_package_id = {$salePackage->id}
				ORDER BY
					name,
					stock_unit
QUERY
			);
			$result->setFetchMode(Db::FETCH_OBJ);
			$i = 0;
			while ($item = $result->fetch()) {
				if ($this->request->isPost()) {
					$item->quantity = $this->request->getPost('product')[$item->id]['quantity'];
				}
				$item->rank = ++$i;
				$existingProducts->push($item);
			}
			$result = $this->db->query(<<<QUERY
				SELECT
					a.id AS user_product_id,
					b.name,
					b.stock_unit
				FROM
					user_product a
					JOIN products b ON a.product_id = b.id
					LEFT JOIN sale_package_product c ON a.id = c.user_product_id AND c.sale_package_id = {$salePackage->id}
				WHERE
					a.user_id = {$this->_user->id} AND
					c.id IS NULL
				ORDER BY
					name,
					stock_unit
QUERY
			);
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($item = $result->fetch()) {
				$newProducts->push($item);
			}
		}
		$this->view->salePackage      = $salePackage;
		$this->view->existingProducts = $existingProducts;
		$this->view->newProducts      = $newProducts;
		$this->view->newProduct       = $newProduct;
		$this->view->quantities       = $quantities;
	}
}