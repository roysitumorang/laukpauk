<?php

namespace Application\Backend\Controllers;

use Application\Models\Product;
use Application\Models\ProductCategory;
use Ds\Set;
use Exception;
use Phalcon\Paginator\Adapter\QueryBuilder;

class ProductCategoriesController extends ControllerBase {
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
				'permalink'     => 'a.permalink',
				'picture'       => 'a.picture',
				'published'     => 'a.published',
				'description'   => 'a.description',
				'metaTitle'     => 'a.metaTitle',
				'metaDesc'      => 'a.metaDesc',
				'metaKeyword'   => 'a.metaKeyword',
				'createdBy'     => 'a.createdBy',
				'createdAt'     => 'a.createdAt',
				'updatedBy'     => 'a.updatedBy',
				'updatedAt'     => 'a.updatedAt',
				'totalProducts' => 'COUNT(DISTINCT b.id)',
			])
			->from(['a' => ProductCategory::class])
			->leftJoin(Product::class, 'a.id = b.productCategoryId', 'b')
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
		$page       = $paginator->paginate();
		$pages      = $this->_setPaginationRange($page);
		$categories = new Set;
		foreach ($page->items as $item) {
			$category = ProductCategory::findFirst($item->id);
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('thumbnail', $category->thumbnail(120));
			$categories->add($item);
		}
		$this->view->keyword    = $keyword;
		$this->view->page       = $page;
		$this->view->pages      = $pages;
		$this->view->categories = $categories;
		$this->_prepareDatas();
	}

	function createAction() {
		$category = new ProductCategory;
		if ($this->request->isPost()) {
			$this->_setModelAttributes($category);
			if ($category->validation() && $category->create()) {
				$this->flashSession->success('Penambahan kategori berhasil.');
				return $this->response->redirect('/admin/product_categories');
			}
			$this->flashSession->error('Penambahan kategori tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($category->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareDatas($category);
	}

	function updateAction($id) {
		$category = ProductCategory::findFirst($id);
		if (!$category) {
			$this->flashSession->error('Kategori tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'product_categories', 'action' => 'index']);
		}
		$oldName = $category->name;
		$category->thumbnail = $category->thumbnail(120);
		if ($this->request->isPost()) {
			$this->_setModelAttributes($category);
			if ($category->validation() && $category->update()) {
				$oldName != $category->name && $this->db->execute("UPDATE products a SET keywords = TO_TSVECTOR('simple', b.name || ' ' || a.name) FROM product_categories b WHERE a.product_category_id = b.id AND b.id = ?", [$category->id]);
				$this->flashSession->success('Update kategori berhasil.');
				return $this->response->redirect("/admin/product_categories/{$category->id}/update");
			}
			$this->flashSession->error('Update kategori tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($category->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareDatas($category);
	}

	function toggleStatusAction($id) {
		if ($this->request->isPost()) {
			$category = ProductCategory::findFirst($id);
			$category ? $category->assign(['published' => $category->published ? 0 : 1])->update() : $this->flashSession->error('Kategori tidak ditemukan!');
		}
		return $this->response->redirect($this->request->get('next'));
	}

	function deletePictureAction($id) {
		if ($this->request->isPost()) {
			$category = ProductCategory::findFirst(['id = ?0 AND picture IS NOT NULL', 'bind' => [$id]]);
			if ($category) {
				$category->deletePicture();
				return $this->response->redirect("/admin/product_categories/{$category->id}/update");
			}
			$this->flashSession->error('Kategori tidak ditemukan!');
		}
		return $this->response->redirect('/admin/product_categories');
	}

	function deleteAction($id) {
		try {
			if (!$category = ProductCategory::findFirst($id)) {
				throw new Exception('Kategori tidak ditemukan.');
			}
			$category->delete();
			$this->flashSession->success('Kategori berhasil dihapus');
		} catch (Exception $e) {
			$this->flashSession->error($e->getMessage());
		}
		return $this->response->redirect('/admin/product_categories');
	}

	private function _prepareDatas(?ProductCategory $category = null) {
		$this->view->category = $category;
	}

	private function _setModelAttributes(&$category) {
		$category->setName($this->request->getPost('name'));
		$category->setNewPermalink($this->request->getPost('new_permalink'));
		$category->setPublished($this->request->getPost('published'));
		$category->setDescription($this->request->getPost('description'));
		$category->setMetaTitle($this->request->getPost('meta_title'));
		$category->setMetaDesc($this->request->getPost('meta_desc'));
		$category->setMetaKeyword($this->request->getPost('meta_keyword'));
		$category->setNewPicture($_FILES['picture'] ?? null);
	}
}