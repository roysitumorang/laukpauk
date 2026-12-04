<?php

namespace Application\Backend\Controllers;

use Application\Models\{ProductGroup, ProductGroupMember};
use Ds\Set;
use Phalcon\Paginator\Adapter\QueryBuilder;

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
				'a.url',
				'a.published',
				'totalProducts' => 'COUNT(b.productId)',
			])
			->from(['a' => ProductGroup::class])
			->leftJoin(ProductGroupMember::class, 'a.id = b.productGroupId', 'b')
			->groupBy('a.id')
			->orderBy('a.name ASC');
		if ($keyword) {
			$builder->where('a.name ILIKE ?0', ["%{$keyword}%"]);
		}
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page          = $paginator->paginate();
		$pages         = $this->_setPaginationRange($page);
		$productGroups = new Set;
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$productGroups->add($item);
		}
		$this->view->setVars([
			'keyword'       => $keyword,
			'productGroups' => $productGroups,
			'page'          => $page,
			'pages'         => $pages,
			'next'          => $this->request->get('_url'),
		]);
	}

	function createAction() {
		$productGroup = new ProductGroup;
		if ($this->request->isPost()) {
			$productGroup->assignColumns($this->request->getPost(), ['name', 'url', 'published']);
			if ($productGroup->validation() && $productGroup->create()) {
				$this->flashSession->success('Penambahan group produk berhasil.');
				return $this->response->redirect('/admin/product_groups');
			}
			$this->flashSession->error('Penambahan group produk tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($productGroup->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->setVars([
			'productGroup' => $productGroup,
			'next'         => $this->request->get('next'),
		]);
	}

	function updateAction($id) {
		if (!$productGroup = ProductGroup::findFirst($id)) {
			$this->flashSession->error('Grup produk tidak ditemukan.');
			return $this->response->redirect('/admin/product_groups');
		}
		$next = $this->request->get('next');
		if (!preg_match('#^/admin/product_groups(/index)?#', $next)) {
			$next = '/admin/product_groups';
		}
		if ($this->request->isPost()) {
			$productGroup->assignColumns($this->request->getPost(), ['name', 'url', 'published']);
			if ($productGroup->validation() && $productGroup->update()) {
				$this->flashSession->success('Update group produk berhasil.');
				return $this->response->redirect($next);
			}
			$this->flashSession->error('Update group produk tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($productGroup->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->setVars([
			'productGroup' => $productGroup,
			'next'         => $next,
		]);
	}

	function toggleStatusAction($id) {
		if ($this->request->isPost()) {
			if ($productGroup = ProductGroup::findFirst($id)) {
				$productGroup->assign(['published' => $productGroup->published ? 0 : 1])->update();
			} else {
				$this->flashSession->error('Grup produk tidak ditemukan!');
			}
		}
		return $this->response->redirect($this->request->get('next'));
	}

	function deleteAction($id) {
		$next = $this->request->get('next');
		if (!preg_match('#^/admin/product_groups(/index)?#', $next)) {
			$next = '/admin/product_groups';
		}
		try {
			if (!$productGroup = ProductGroup::findFirst($id)) {
				throw new \Exception('Grup produk tidak ditemukan.');
			}
			if (ProductGroupMember::findFirstByProductGroupId($productGroup->id)) {
				throw new \Exception('Grup produk tidak dapat dihapus.');
			}
			$productGroup->delete();
			$this->flashSession->success('Grup produk berhasil dihapus');
		} catch (\Exception $e) {
			$this->flashSession->error($e->getMessage());
		}
		return $this->response->redirect($next);
	}
}