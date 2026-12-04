<?php

namespace Application\Backend\Controllers;

use Application\Models\Release;
use DateTime;
use IntlDateFormatter;
use Phalcon\Paginator\Adapter\QueryBuilder;

class ReleasesController extends ControllerBase {
	private $_dateFormatter;

	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Options');
		if ($this->dispatcher->getActionName() != 'index') {
			$this->view->userTypes = Release::USER_TYPES;
		} else {
			$this->_dateFormatter = new IntlDateFormatter(
				'id_ID',
				IntlDateFormatter::FULL,
				IntlDateFormatter::NONE,
				$this->currentDatetime->getTimezone(),
				IntlDateFormatter::GREGORIAN,
				'EEEE, d MMMM yyyy'
			);
		}
	}

	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$paginator   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['order' => 'id DESC'])->from(Release::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page     = $paginator->paginate();
		$pages    = $this->_setPaginationRange($page);
		$releases = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('createdAt', $this->_dateFormatter->format(new DateTime($item->createdAt, $this->currentDatetime->getTimezone())));
			$item->writeAttribute('features', nl2br($item->features));
			$releases[] = $item;
		}
		$this->view->releases = $releases;
		$this->view->page     = $page;
		$this->view->pages    = $pages;
	}

	function createAction() {
		$release           = new Release;
		$release->userType = Release::USER_TYPES[0];
		if ($this->request->isPost()) {
			$this->_setModelAttributes($release);
			if ($release->validation() && $release->create()) {
				$this->flashSession->success('Penambahan data berhasil.');
				return $this->response->redirect('/admin/releases');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($release->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->release = $release;
	}

	function updateAction($id) {
		if (!$release = Release::findFirst($id)) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'releases', 'action' => 'index']);
		}
		if ($this->request->isPost()) {
			$this->_setModelAttributes($release);
			if ($release->validation() && $release->update()) {
				$this->flashSession->success('Update data berhasil.');
				return $this->response->redirect('/admin/releases');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($release->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->release = $release;
	}

	private function _setModelAttributes(Release &$release) {
		$release->setVersion($this->request->getPost('version'));
		$release->setUserType($this->request->getPost('user_type'));
		$release->setFeatures($this->request->getPost('features'));
	}
}