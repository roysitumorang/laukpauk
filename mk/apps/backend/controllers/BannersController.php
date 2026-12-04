<?php

namespace Application\Backend\Controllers;

use Application\Models\Banner;
use Phalcon\Paginator\Adapter\QueryBuilder;

class BannersController extends ControllerBase {
	function indexAction() {
		$banners     = [];
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int', 1);
		$offset      = ($currentPage - 1) * $limit;
		$pagination  = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['order' => 'id DESC'])->from(Banner::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$banners[] = $item;
		}
		$this->view->menu       = $this->_menu('Content');
		$this->view->pagination = $pagination;
		$this->view->pages      = $this->_setPaginationRange($pagination);
		$this->view->banners    = $banners;
		// createAction() forwards here with the submitted banner
		$this->view->banner   ??= new Banner();
	}

	function createAction() {
		$banner = new Banner;
		if ($this->request->isPost()) {
			$banner->assignColumns($this->request->getPost(), ['published']);
			if ($this->request->hasFiles()) {
				$banner->setNewFile(array_find($this->request->getUploadedFiles(), fn($file) => $file->getKey() == 'new_file'));
			}
			if ($banner->validation() && $banner->create()) {
				$this->flashSession->success('Penambahan banner berhasil.');
				return $this->response->redirect('/admin/banners');
			}
			$this->flashSession->error('Penambahan banner tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($banner->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->banner = $banner;
		$this->dispatcher->forward(['action' => 'index']);
	}

	function toggleStatusAction($id) {
		if ($this->request->isPost()) {
			if (!$banner = Banner::findFirst($id)) {
				$this->flashSession->error('Banner tidak ditemukan.');
			} else {
				$banner->assign(['published' => $banner->published ? 0 : 1])->update();
			}
		}
		return $this->response->redirect('/admin/banners');
	}

	function deleteAction($id) {
		if ($this->request->isPost()) {
			if (!$banner = Banner::findFirst($id)) {
				$this->flashSession->error('Banner tidak ditemukan.');
			} else {
				$banner->delete();
				$this->flashSession->success('Banner berhasil dihapus');
			}
		}
		return $this->response->redirect('/admin/banners');
	}
}