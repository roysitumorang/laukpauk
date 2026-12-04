<?php

namespace Application\Backend\Controllers;

use Application\Models\NotificationTemplate;
use Phalcon\Paginator\Adapter\QueryBuilder;

class NotificationTemplatesController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Options');
	}

	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$paginator   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder([])->from(NotificationTemplate::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page                  = $paginator->paginate();
		$pages                 = $this->_setPaginationRange($page);
		$notificationTemplates = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$notificationTemplates[] = $item;
		}
		$this->view->notificationTemplates = $notificationTemplates;
		$this->view->page                  = $page;
		$this->view->pages                 = $pages;
	}

	function createAction() {
		$notificationTemplate = new NotificationTemplate;
		if ($this->request->isPost()) {
			$this->_setModelAttributes($notificationTemplate);
			if ($notificationTemplate->validation() && $notificationTemplate->create()) {
				$this->flashSession->success('Penambahan data berhasil.');
				return $this->response->redirect('/admin/notification_templates');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($notificationTemplate->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->notificationTemplate = $notificationTemplate;
	}

	function updateAction($id) {
		$notificationTemplate = NotificationTemplate::findFirst($id);
		if (!$notificationTemplate) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'notification_templates', 'action' => 'index']);
		}
		if ($this->request->isPost()) {
			$this->_setModelAttributes($notificationTemplate);
			if ($notificationTemplate->validation() && $notificationTemplate->update()) {
				$this->flashSession->success('Update data berhasil.');
				return $this->response->redirect('/admin/notification_templates');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($notificationTemplate->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->notificationTemplate = $notificationTemplate;
	}

	private function _setModelAttributes(NotificationTemplate &$notificationTemplate) {
		$notificationTemplate->setName($this->request->getPost('name'));
		$notificationTemplate->setTitle($this->request->getPost('title'));
		$notificationTemplate->setAdminTargetUrl($this->request->getPost('admin_target_url'));
		$notificationTemplate->setMerchantTargetUrl($this->request->getPost('merchant_target_url'));
		$notificationTemplate->setOldMobileTargetUrl($this->request->getPost('old_mobile_target_url'));
		$notificationTemplate->setNewMobileTargetUrl($this->request->getPost('new_mobile_target_url'));
	}
}