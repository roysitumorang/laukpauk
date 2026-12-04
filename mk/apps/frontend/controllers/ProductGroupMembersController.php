<?php

namespace Application\Frontend\Controllers;

use Application\Models\Product;
use Application\Models\User;
use Application\Models\UserProduct;
use Application\Models\ProductGroup;
use Application\Models\ProductGroupMember;
use Exception;
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class ProductGroupMembersController extends ControllerBase {
	private $_productGroup;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$productCategories = [];
		$productGroups     = [];
		if ($this->request->isGet()) {
			$result = $this->db->query("SELECT a.id, a.name, COUNT(b.product_id) AS total_products FROM product_groups a LEFT JOIN product_group_member b ON a.id = b.product_group_id WHERE a.user_id = {$this->currentUser->id} GROUP BY a.id ORDER BY a.name");
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($item = $result->fetch()) {
				$productGroups[] = $item;
			}
			if (!$productGroups) {
				$this->flashSession->error('Belum ada group produk.');
				return $this->response->redirect('/product_groups');
			}
		}
		$productGroupId = $this->dispatcher->getParam('product_group_id', 'int');
		if ($productGroupId) {
			$this->_productGroup = ProductGroup::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $productGroupId]]);
		}
		if (!$this->_productGroup) {
			$this->_productGroup = ProductGroup::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $productGroups[0]->id]]);
		}
		$result = $this->db->query("SELECT a.id, a.name, COUNT(b.id) AS total_products FROM product_categories a LEFT JOIN products b ON a.id = b.product_category_id WHERE a.user_id = {$this->currentUser->id} GROUP BY a.id ORDER BY a.name");
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($item = $result->fetch()) {
			$productCategories[] = $item;
		}
		$this->view->menu              = $this->_menu('Products');
		$this->view->productGroup      = $this->_productGroup;
		$this->view->productGroups     = $productGroups;
		$this->view->productCategories = $productCategories;
	}

	function indexAction() {
		$productCategoryId = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword           = $this->dispatcher->getParam('keyword');
		$limit             = 16;
		$currentPage       = $this->dispatcher->getParam('page', 'int') ?: 1;
		$products          = [];
		$builder           = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.name',
				'a.stockUnit',
				'a.published',
				'a.picture',
				'a.thumbnails',
			])
			->from(['a' => Product::class])
			->join(UserProduct::class, 'a.id = b.productId', 'b')
			->join(User::class, 'b.userId = c.id', 'c')
			->join(ProductGroupMember::class, 'a.id = d.productId AND d.productGroupId = ' . $this->_productGroup->id, 'd')
			->where("d.productGroupId = {$this->_productGroup->id}")
			->groupBy('a.id')
			->orderBy('a.name ASC, a.stockUnit ASC');
		if ($productCategoryId) {
			$builder->andWhere("a.productCategoryId = {$productCategoryId}");
		}
		if ($keyword) {
			$builder->andWhere("a.name ILIKE '%{$keyword}%'");
		}
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		foreach ($page->items as $item) {
			if ($item->picture) {
				$item->thumbnails = explode(',', $item->thumbnails);
			}
			$products[] = $item;
		}
		$this->view->productCategoryId = $productCategoryId;
		$this->view->products          = $products;
		$this->view->keyword           = $keyword;
		$this->view->page              = $page;
		$this->view->pages             = $pages;
	}

	function createAction() {
		$productIds = [];
		if ($this->request->isPost() && ($productIds = $this->request->getPost('product_ids'))) {
			foreach ($productIds as $productId) {
				if ($this->db->fetchColumn('SELECT COUNT(1) FROM products a JOIN user_product b ON a.id = b.product_id JOIN users c ON b.user_id = c.id WHERE a.id = ? AND c.id = ?', [$productId, $this->currentUser->id]) && !$this->db->fetchColumn('SELECT COUNT(1) FROM product_group_member WHERE product_group_id = ? AND product_id = ?', [$this->_productGroup->id, $productId])) {
					$link = new ProductGroupMember;
					$link->assign(['productGroupId' => $this->_productGroup->id, 'productId' => $productId])->create();
				}
			}
			$productGroups = [];
			$result        = $this->db->query("SELECT a.id, a.name, COUNT(b.product_id) AS total_products FROM product_groups a LEFT JOIN product_group_member b ON a.id = b.product_group_id WHERE a.user_id = {$this->currentUser->id} GROUP BY a.id ORDER BY a.name");
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($item = $result->fetch()) {
				$productGroups[] = $item;
			}
			$this->view->productGroups = $productGroups;
			$this->flashSession->success('Penambahan data berhasil.');
		}
		$productCategoryId = $this->dispatcher->getParam('product_category_id', 'int');
		$keyword           = $this->dispatcher->getParam('keyword');
		$limit             = 16;
		$currentPage       = $this->dispatcher->getParam('page', 'int') ?: 1;
		$products          = [];
		$builder           = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.name',
				'a.stockUnit',
				'a.published',
				'a.picture',
				'a.thumbnails',
			])
			->from(['a' => Product::class])
			->join(UserProduct::class, 'a.id = b.productId', 'b')
			->join(User::class, 'b.userId = c.id', 'c')
			->leftJoin(ProductGroupMember::class, 'a.id = d.productId' . ($this->_productGroupId ? ' AND d.productGroupId = ' . $this->_productGroup->id : ''), 'd')
			->where("c.id = {$this->currentUser->id}")
			->andWhere('d.productId IS NULL')
			->groupBy('a.id')
			->orderBy('a.name ASC, a.stockUnit ASC');
		if ($productCategoryId) {
			$builder->andWhere("a.productCategoryId = {$productCategoryId}");
		}
		if ($keyword) {
			$builder->andWhere("a.name ILIKE '%{$keyword}%'");
		}
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		foreach ($page->items as $item) {
			if ($item->picture) {
				$item->thumbnails = explode(',', $item->thumbnails);
			}
			$products[] = $item;
		}
		$this->view->products          = $products;
		$this->view->productCategoryId = $productCategoryId;
		$this->view->productIds        = $productIds;
		$this->view->keyword           = $keyword;
		$this->view->page              = $page;
		$this->view->pages             = $pages;
	}

	function deleteAction() {
		try {
			$productId = $this->dispatcher->getParam('product_id', 'int');
			if (!$productId || !($link = ProductGroupMember::findFirst(['productGroupId = ?0 AND productId = ?1', 'bind' => [$this->_productGroup->id, $productId]]))) {
				throw new Exception('Data tidak ditemukan.');
			}
			$link->delete();
			$this->flashSession->success('Data berhasil dihapus');
		} catch (Exception $e) {
			$this->flashSession->error($e->getMessage());
		}
			return $this->response->redirect("/product_group_members/index/product_group_id:{$this->_productGroup->id}");
	}

	function truncateAction() {
		$this->db->execute('DELETE FROM product_group_member WHERE product_group_id = ?', [$this->_productGroup->id]);
		$this->flashSession->success('Data berhasil dihapus');
		return $this->response->redirect("/product_group_members/index/product_group_id:{$this->_productGroup->id}");
	}
}