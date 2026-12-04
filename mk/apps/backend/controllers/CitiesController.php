<?php

namespace Application\Backend\Controllers;

use Application\Models\{City, Province};
use Phalcon\Paginator\Adapter\QueryBuilder;

class CitiesController extends ControllerBase {
	private $_province;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		if (!($provinceId = $this->dispatcher->getParam('province_id', 'int')) || !($this->_province = Province::findFirstById($provinceId))) {
			$this->flashSession->error('Propinsi tidak ditemukan!');
			$this->response->redirect('/admin/provinces');
			$this->response->sendHeaders();
		}
	}

	function indexAction() {
		$this->_render();
	}

	function createAction() {
		$city           = new City;
		$city->province = $this->_province;
		if ($this->request->isPost()) {
			$city->assignColumns($this->request->getPost(), ['type', 'name']);
			if ($city->validation() && $city->create()) {
				$page = $this->dispatcher->getParam('page', 'int', 1);
				$this->flashSession->success('Penambahan kabupaten / kota berhasil!');
				return $this->response->redirect('/admin/cities/index/province_id:' . $this->_province->id . ($page > 1 ? '/page:' . $page : ''));
			}
			foreach ($city->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_render($city);
	}

	function updateAction($id) {
		$city = $this->_province->getRelated('cities', ['id = ?0', 'bind' => [$id]])->getFirst();
		$page = $this->dispatcher->getParam('page', 'int', 1);
		if (!$city) {
			$this->flashSession->error('Kabupaten / kota tidak ditemukan!');
			return $this->response->redirect('/admin/cities/index/province_id:' . $this->_province->id . ($page > 1 ? '/page:' . $page : ''));
		}
		if ($this->request->isPost()) {
			$city->assignColumns($this->request->getPost(), ['type', 'name']);
			if ($city->validation() && $city->update()) {
				$this->flashSession->success('Update kabupaten / kota berhasil!');
				return $this->response->redirect('/admin/cities/index/province_id:' . $this->_province->id . ($page > 1 ? '/page:' . $page : ''));
			}
			foreach ($city->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_render($city);
	}

	private function _render(?City $city = null) {
		$cities      = [];
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int', 1);
		$offset      = ($currentPage - 1) * $limit;
		$pagination  = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['provinceId = ?0', 'bind' => [$this->_province->id], 'order' => 'type, name'])->from(City::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$cities[] = $item;
		}
		$this->view->setVars([
			'menu'       => $this->_menu('Options'),
			'activeTab'  => 'cities',
			'province'   => $this->_province,
			'cities'     => $cities,
			'pagination' => $pagination,
			'pages'      => $this->_setPaginationRange($pagination),
			'types'      => array_combine(City::TYPES, City::TYPES),
			'city'       => $city,
		]);
	}
}
