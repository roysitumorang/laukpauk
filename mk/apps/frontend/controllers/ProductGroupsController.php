<?php

namespace Application\Frontend\Controllers;

use Application\Models\ProductGroup;
use Application\Models\ProductGroupMember;
use Exception;
use Phalcon\Paginator\Adapter\QueryBuilder as PaginatorQueryBuilder;

class ProductGroupsController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Products');
	}

	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$keyword     = $this->dispatcher->getParam('keyword');
		$builder     = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.name',
				'a.published',
				'totalProducts' => 'COUNT(b.productId)',
			])
			->from(['a' => ProductGroup::class])
			->leftJoin(ProductGroupMember::class, 'a.id = b.productGroupId', 'b')
			->where("a.userId = {$this->currentUser->id}")
			->groupBy('a.id')
			->orderBy('a.name ASC');
		if ($keyword) {
			$builder->andWhere('a.name ILIKE ?0', ["%{$keyword}%"]);
		}
		$paginator = new PaginatorQueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page          = $paginator->paginate();
		$pages         = $this->_setPaginationRange($page);
		$productGroups = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$productGroups[] = $item;
		}
		$this->view->keyword       = $keyword;
		$this->view->productGroups = $productGroups;
		$this->view->page          = $paginator->paginate();
		$this->view->pages         = $pages;
	}

	function createAction() {
		$productGroup = new ProductGroup;
		if ($this->request->isPost()) {
			$productGroup->userId    = $this->currentUser->id;
			$productGroup->name      = $this->request->getPost('name');
			$productGroup->published = $this->request->getPost('published');
			if ($productGroup->validation() && $productGroup->create()) {
				$this->flashSession->success('Penambahan data berhasil.');
				return $this->response->redirect('/product_groups');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($productGroup->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->productGroup = $productGroup;
	}

	function updateAction($id) {
		$productGroup = ProductGroup::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $id]]);
		if (!$productGroup) {
			$this->flashSession->error('Group produk tidak ditemukan.');
			return $this->response->redirect('/product_groups');
		}
		if ($this->request->isPost()) {
			$productGroup->name      = $this->request->getPost('name');
			$productGroup->published = $this->request->getPost('published');
			if ($productGroup->validation() && $productGroup->update()) {
				$this->flashSession->success('Update data berhasil.');
				return $this->response->redirect('/product_groups');
			}
			$this->flashSession->error('Update data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($productGroup->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->productGroup = $productGroup;
	}

	function publishAction($id) {
		if ($this->request->isPost()) {
			$productGroup = ProductGroup::findFirst(['userId = ?0 AND id = ?1 AND published = 0', 'bind' => [$this->currentUser->id, $id]]);
			if ($productGroup) {
				$productGroup->assign(['published' => 1])->update();
			} else {
				$this->flashSession->error('Group produk tidak ditemukan!');
			}
		}
		return $this->response->redirect($this->request->get('next'));
	}

	function unpublishAction($id) {
		if ($this->request->isPost()) {
			$productGroup = ProductGroup::findFirst(['userId = ?0 AND id = ?1 AND published = 1', 'bind' => [$this->currentUser->id, $id]]);
			if ($productGroup) {
				$productGroup->assign(['published' => 0])->update();
			} else {
				$this->flashSession->error('Group produk tidak ditemukan!');
			}
		}
		return $this->response->redirect($this->request->get('next'));
	}

	function deleteAction($id) {
		try {
			$productGroup = ProductGroup::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $id]]);
			if (!$productGroup) {
				throw new Exception('Data tidak ditemukan.');
			}
			if (ProductGroupMember::findFirstByProductGroupId($productGroup->id)) {
				throw new Exception('Data tidak dapat dihapus.');
			}
			$productGroup->delete();
			$this->flashSession->success('Data berhasil dihapus');
		} catch (Exception $e) {
			$this->flashSession->error($e->getMessage());
		}
		return $this->response->redirect('/product_groups');
	}
}
