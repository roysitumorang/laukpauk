<?php

namespace Application\Backend\Controllers;

use Application\Models\Subdistrict;
use Application\Models\Village;
use Phalcon\Paginator\Adapter\QueryBuilder;

class VillagesController extends ControllerBase {
	private $_subdistrict;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		if (!($subdistrictId = $this->dispatcher->getParam('subdistrict_id', 'int')) || !($this->_subdistrict = Subdistrict::findFirstById($subdistrictId))) {
			$this->flashSession->error('Kecamatan tidak ditemukan!');
			$this->response->redirect('/admin/provinces');
			$this->response->sendHeaders();
		}
	}

	function indexAction() {
		$this->_render();
	}

	function createAction() {
		$village              = new Village;
		$village->subdistrict = $this->_subdistrict;
		if ($this->request->isPost()) {
			$village->setName($this->request->getPost('name'));
			if ($village->validation() && $village->create()) {
				$page = $this->dispatcher->getParam('page', 'int') ?: 1;
				$this->flashSession->success('Penambahan kelurahan berhasil!');
				return $this->response->redirect('/admin/villages/index/subdistrict_id:' . $this->_subdistrict->id . ($page > 1 ? '/page:' . $page : ''));
			}
			foreach ($village->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_render($village);
	}

	function updateAction($id) {
		$village = $this->_subdistrict->getRelated('villages', ['id = ?0', 'bind' => [$id]])->getFirst();
		$page    = $this->dispatcher->getParam('page', 'int') ?: 1;
		if (!$village) {
			$this->flashSession->error('Kelurahan tidak ditemukan!');
			return $this->response->redirect('/admin/villages/index/subdistrict_id:' . $this->_subdistrict->id . ($page > 1 ? '/page:' . $page : ''));
		}
		if ($this->request->isPost()) {
			$village->setName($this->request->getPost('name'));
			if ($village->validation() && $village->update()) {
				$this->flashSession->success('Update kelurahan berhasil!');
				return $this->response->redirect('/admin/villages/index/subdistrict_id:' . $this->_subdistrict->id . ($page > 1 ? '/page:' . $page : ''));
			}
			foreach ($village->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_render($village);
	}

	private function _render(?Village $village = null) {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$paginator   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['subdistrictId = ?0', 'bind' => [$this->_subdistrict->id], 'order' => 'name'])->from(Village::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page     = $paginator->paginate();
		$pages    = $this->_setPaginationRange($page);
		$villages = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$villages[] = $item;
		}
		$city                    = $this->_subdistrict->city;
		$this->view->menu        = $this->_menu('Options');
		$this->view->activeTab   = 'villages';
		$this->view->subdistrict = $this->_subdistrict;
		$this->view->city        = $city;
		$this->view->province    = $city->province;
		$this->view->villages    = $villages;
		$this->view->page        = $page;
		$this->view->pages       = $pages;
		if ($village) {
			$this->view->village = $village;
		}
	}
}
