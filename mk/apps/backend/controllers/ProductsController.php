<?php

namespace Application\Backend\Controllers;

use Application\Models\{Product, ProductCategory, User, UserProduct};
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class ProductsController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Products');
	}

	function indexAction() {
		$products    = [];
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int', 1);
		$offset      = ($currentPage - 1) * $limit;
		$categoryId  = $this->dispatcher->getParam('category_id', 'int');
		$published   = $this->dispatcher->getParam('published', 'int');
		$keyword     = $this->dispatcher->getParam('keyword', 'string');
		$next        = '/admin/products/index';
		$conditions  = ['', 'bind' => [], 'order' => 'id DESC'];
		$this->_prepareDatas();
		if ($categoryId) {
			$conditions[0]                     .= ($conditions[0] ? ' AND' : '') . ' productCategoryId = :category_id:';
			$conditions['bind']['category_id']  = $categoryId;
			$next                              .= "/category_id:{$categoryId}";
		}
		if (ctype_digit((string) $published)) {
			$conditions[0]                   .= ($conditions[0] ? ' AND' : '') . ' published = :published:';
			$conditions['bind']['published']  = $published;
			$next                            .= "/published:{$published}";
		}
		if ($keyword) {
			if (ctype_digit((string) $keyword)) {
				$conditions[0]            .= ($conditions[0] ? ' AND' : '') . ' id = :id:';
				$conditions['bind']['id']  = $keyword;
			} else if ($keyword) {
				$conditions[0]              .= ($conditions[0] ? ' AND' : '') . ' name LIKE :name:';
				$conditions['bind']['name']  = '%' . $keyword . '%';
			}
			$next .= "/keyword:{$keyword}";
		}
		$pagination = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder($conditions)->from(Product::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$products[] = $item;
		}
		$this->view->setVars([
			'pagination' => $pagination,
			'pages'      => $this->_setPaginationRange($pagination),
			'products'   => $products,
			'keyword'    => $keyword,
			'categoryId' => $categoryId,
			'published'  => $published,
			'next'       => $next,
		]);
	}

	function createAction() {
		$product = new Product;
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($product);
			if ($product->validation() && $product->create()) {
				$this->flashSession->success('Penambahan produk berhasil.');
				return $this->response->redirect('/admin/products');
			}
			$this->flashSession->error('Penambahan produk tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($product->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareDatas();
		$this->view->setVars([
			'product'  => $product,
			'pictures' => [],
		]);
	}

	function updateAction($id) {
		if (!$product = Product::findFirst($id)) {
			$this->flashSession->error('Produk tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'products', 'action' => 'index']);
		}
		$next = $this->request->get('next');
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($product);
			if ($product->validation() && $product->update()) {
				$this->flashSession->success('Update produk berhasil.');
				return $this->response->redirect($next);
			}
			$this->flashSession->error('Update produk tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($product->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareDatas();
		$this->view->setVars([
			'product'   => $product,
			'activeTab' => 'product',
			'next'      => $next,
		]);
	}

	function toggleStatusAction($id) {
		if ($this->request->isPost()) {
			if (!$product = Product::findFirst($id)) {
				$this->flashSession->error('Produk tidak ditemukan.');
			} else {
				$product->assign(['published' => $product->published ? 0 : 1])->update();
			}
		}
		return $this->response->redirect($this->request->getQuery('next'));
	}

	function deletePictureAction($id) {
		if ($this->request->isPost()) {
			if (!$product = Product::findFirst(['id = ?0 AND picture IS NOT NULL', 'bind' => [$id]])) {
				$this->flashSession->error('Produk tidak ditemukan.');
			} else {
				$product->deletePicture();
				$this->flashSession->success('Gambar berhasil dihapus');
			}
		}
		return $this->response->redirect("/admin/products/{$id}/update?next=" . $this->request->get('next'));
	}

	function deleteAction($id) {
		if ($this->request->isPost()) {
			if (!$product = Product::findFirst($id)) {
				$this->flashSession->error('Produk tidak ditemukan.');
			} else {
				$product->delete();
				$this->flashSession->success('Produk berhasil dihapus');
			}
		}
		return $this->response->redirect('/admin/products');
	}

	function merchantsAction($id) {
		if (!$product = Product::findFirst($id)) {
			$this->flashSession->error('Produk tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'products', 'action' => 'index']);
		}
		$users       = [];
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int', 1);
		$offset      = ($currentPage - 1) * $limit;
		$keyword     = $this->dispatcher->getParam('keyword', 'string');
		$builder     = $this->modelsManager->createBuilder()
			->columns(['c.company'])
			->from(['a' => Product::class])
			->join(UserProduct::class, 'a.id = b.productId', 'b')
			->join(User::class, 'b.userId = c.id', 'c')
			->where('a.id = ' . $product->id)
			->andWhere('c.status = 1')
			->orderBy('c.company');
		$pagination = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$users[] = $item;
		}
		$this->view->setVars([
			'pagination' => $pagination,
			'pages'      => $this->_setPaginationRange($pagination),
			'product'    => $product,
			'users'      => $users,
			'keyword'    => $keyword,
			'activeTab'  => 'merchants',
		]);
	}

	private function _prepareDatas() {
		$categories = [];
		$result     = $this->db->query('SELECT a.id, a.name, COUNT(b.id) AS total_products FROM product_categories a LEFT JOIN products b ON a.id = b.product_category_id GROUP BY a.id ORDER BY a.user_id NULLS FIRST, a.name ASC');
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$categories[$row->id] = $row->name . ' (' . $row->total_products . ')';
		}
		$this->view->categories = $categories;
	}

	private function _assignModelAttributes(Product &$product) {
		if ($productCategoryId = $this->request->getPost('product_category_id')) {
			$product->category = ProductCategory::findFirst($productCategoryId);
		}
		$product->assignColumns($this->request->getPost(), [
			'name',
			'stockUnit',
			'description',
			'published',
		]);
		if ($this->request->hasFiles()) {
			$product->setNewPicture(array_find($this->request->getUploadedFiles(), fn($file) => $file->getKey() == 'new_picture'));
		}
	}
}