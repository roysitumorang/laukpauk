<?php

namespace Application\Backend\Controllers;

use Application\Models\Product;
use Application\Models\ProductCategory;
use Application\Models\UserProduct;
use Application\Models\Role;
use Application\Models\User;
use Phalcon\Paginator\Adapter\QueryBuilder;

class UserProductsController extends ControllerBase {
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
	}

	function indexAction() {
		$this->_render(null, $this->dispatcher->getParam('page', 'int') ?: 1);
	}

	function createAction() {
		$userProduct = new UserProduct;
		if ($this->request->isPost()) {
			$productId              = $this->request->getPost('product_id', 'int');
			$userProduct->productId = Product::findFirst(['published = 1 AND id = ?0', 'bind' => [$productId]])->id;
			$userProduct->userId    = $this->_user->id;
			$userProduct->setPrice($this->request->getPost('price'));
			$userProduct->setStock($this->request->getPost('stock'));
			if ($userProduct->validation() && $userProduct->create()) {
				$this->flashSession->success('Penambahan produk berhasil!');
				return $this->response->redirect("/admin/users/{$this->_user->id}/products");
			}
			foreach ($userProduct->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_render($userProduct);
		$this->view->render('user_products', 'index');
	}

	function updateAction() {
		$page = $this->dispatcher->getParam('page', 'int') ?: 1;
		if ($this->request->isPost()) {
			$input = filter_input_array(INPUT_POST, [
				'id'    => ['filter' => FILTER_VALIDATE_INT, 'flags' => FILTER_REQUIRE_ARRAY],
				'price' => ['filter' => FILTER_VALIDATE_INT, 'flags' => FILTER_REQUIRE_ARRAY],
				'stock' => ['filter' => FILTER_VALIDATE_INT, 'flags' => FILTER_REQUIRE_ARRAY],
			]);
			foreach ($input['id'] as $k => $id) {
				$userProduct = UserProduct::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->_user->id, $id]]);
				if ($userProduct) {
					$userProduct->setPrice(max($input['price'][$k] ?: 0, 0));
					$userProduct->setStock(max($input['stock'][$k] ?: 0, 0));
					$userProduct->update();
				}
			}
			$this->flashSession->success('Update produk berhasil!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/products" . ($page > 1 ? '/index/page:' . $page : ''));
		}
		$this->_render(null, $page);
	}

	function publishAction($id) {
		$userProduct = UserProduct::findFirst(['userId = ?0 AND productId = ?1 AND published = 0', 'bind' => [$this->_user->id, $id]]);
		if (!$userProduct) {
			$this->flashSession->error('Produk tidak ditemukan!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/products");
		}
		$userProduct->assign(['published' => 1])->update();
		return $this->response->redirect($this->request->get('next'));
	}

	function unpublishAction($id) {
		$userProduct = UserProduct::findFirst(['userId = ?0 AND productId = ?1 AND published = 1', 'bind' => [$this->_user->id, $id]]);
		if (!$userProduct) {
			$this->flashSession->error('Produk tidak ditemukan!');
			return $this->response->redirect("/admin/users/{$this->_user->id}/products");
		}
		$userProduct->assign(['published' => 0])->update();
		return $this->response->redirect($this->request->get('next'));
	}

	function deleteAction($id) {
		if ($this->request->isPost() &&
			($userProduct = UserProduct::findFirst(['userId = ?0 AND productId = ?1', 'bind' => [$this->_user->id, $id]]))) {
			$userProduct->delete();
		}
		return $this->response->redirect($this->request->get('next'));
	}

	private function _render(?UserProduct $userProduct = null, $currentPage = 1) {
		$limit        = $this->config->perPage;
		$offset       = ($currentPage - 1) * $limit;
		$userProducts = [];
		$categories   = [];
		$products     = [];
		$searchQuery  = $this->dispatcher->getParam('keyword', 'string') ?: null;
		$builder      = $this->modelsManager->createBuilder()
			->columns([
				'b.id',
				'b.userId',
				'b.productId',
				'category' => 'd.name',
				'c.name',
				'c.stockUnit',
				'b.price',
				'b.stock',
				'b.published',
			])
			->from(['a' => User::class])
			->join(UserProduct::class, 'a.id = b.userId', 'b')
			->join(Product::class, 'b.productId = c.id', 'c')
			->join(ProductCategory::class, 'c.productCategoryId = d.id', 'd')
			->orderBy('d.name, c.name, c.stockUnit')
			->where('a.id = ' . $this->_user->id);
		if ($searchQuery) {
			$keywords = preg_split('/ /', $searchQuery, -1, PREG_SPLIT_NO_EMPTY);
			foreach ($keywords as $keyword) {
				$builder->andWhere("c.name ILIKE '%{$keyword}%'");
			}
		}
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$userProducts[] = $item;
		}
		foreach (ProductCategory::find(['published = 1', 'order' => 'name']) as $category) {
			$categoryProducts = [];
			foreach ($category->getProducts(['published = 1 AND NOT EXISTS(SELECT 1 FROM Application\Models\UserProduct WHERE Application\Models\UserProduct.productId = Application\Models\Product.id AND Application\Models\UserProduct.userId = ?0)', 'bind' => [$this->_user->id], 'columns' => 'id, name, stockUnit', 'order' => 'name, stockUnit']) as $product) {
				$categoryProducts[] = $product;
			}
			if ($categoryProducts) {
				$categories[]            = $category;
				$products[$category->id] = $categoryProducts;
			}
		}
		$this->view->menu            = $this->_menu('Members');
		$this->view->user            = $this->_user;
		$this->view->pages           = $pages;
		$this->view->page            = $page;
		$this->view->userProducts    = $userProducts;
		$this->view->categories      = $categories;
		$this->view->products        = $products;
		$this->view->currentProducts = $categories ? $products[$categories[0]->id] : [];
		$this->view->keyword         = $searchQuery;
		$this->view->next            = $this->request->getServer('REQUEST_URI');
		$this->view->userProduct     = $userProduct ?? new UserProduct();
	}
}