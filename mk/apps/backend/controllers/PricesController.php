<?php

namespace Application\Backend\Controllers;

use Application\Models\Product;
use Application\Models\User;
use Application\Models\UserProduct;
use Phalcon\Paginator\Adapter\QueryBuilder;

class PricesController extends ControllerBase {
	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$keyword     = $this->dispatcher->getParam('keyword', 'string');
		$builder     = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'c.company',
				'b.name',
				'b.stockUnit',
				'a.price',
			])
			->from(['a' => UserProduct::class])
			->join(Product::class, 'a.productId = b.id', 'b')
			->join(User::class, 'a.userId = c.id', 'c')
			->orderBy('b.name, b.stockUnit, c.company')
			->where('c.status = 1');
		if ($keyword) {
			$keywordPlaceholder = "%{$keyword}%";
			$builder->andWhere('b.name ILIKE ?0', [$keywordPlaceholder]);
		}
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page     = $paginator->paginate();
		$pages    = $this->_setPaginationRange($page);
		$products = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$products[] = $item;
		}
		$this->view->menu     = $this->_menu('Products');
		$this->view->page     = $page;
		$this->view->pages    = $pages;
		$this->view->keyword  = $keyword;
		$this->view->products = $products;
	}

	function updateAction() {
		$prices = $this->request->getPost('prices');
		if ($this->request->isPost()) {
			foreach ($prices as $id => $price) {
				if (($userProduct = UserProduct::findFirst($id)) && filter_var($price, FILTER_VALIDATE_INT)) {
					$userProduct->assign(['price' => $price])->update();
				}
			}
			$this->flashSession->success('Update harga berhasil.');
		}
		$this->dispatcher->forward(['action' => 'index']);
	}
}