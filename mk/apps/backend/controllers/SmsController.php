<?php

namespace Application\Backend\Controllers;

use Application\Models\Role;
use Application\Models\Sms;
use Application\Models\User;
use Phalcon\Paginator\Adapter\QueryBuilder;

class SmsController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Mailbox');
	}

	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$paginator   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['userId = ?0', 'bind' => [$this->currentUser->id], 'order' => 'id DESC'])->from(Sms::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		$texts = [];
		foreach ($page->items as $item) {
			$recipients = $item->countRecipients() > 1 ? 'Semua Member' : $item->getRelated('recipients')->getFirst()->name;
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('recipients', $recipients);
			$texts[] = $item;
		}
		$this->view->texts = $texts;
		$this->view->pages = $pages;
		$this->view->page  = $page;
	}

	function createAction() {
		$sms        = new Sms;
		$roles      = [];
		$recipients = [];
		$roleId     = '';
		$userId     = '';
		$condition  = 'status = 1';
		foreach (Role::find(["name IN('Merchant', 'Buyer')", 'column' => 'id, name', 'order' => 'LOWER(name) DESC']) as $item) {
			$roles[] = $item;
		}
		if ($this->request->isPost()) {
			$roleId = $this->request->getPost('role_id', 'int');
			$userId = $this->request->getPost('user_id');
			if ($roleId && $role = Role::findFirst("name IN('Merchant', 'Buyer') AND id = {$roleId}")) {
				$condition .= " AND roleId = {$role->id}";
			}
			if ($userId && $user = User::findFirst("status = 1 AND id = {$userId}")) {
				$condition .= " AND id = {$user->id}";
			}
			foreach (User::find([$condition, 'order' => 'LOWER(name)']) as $item) {
				$recipients[] = $item;
			}
			if (!$recipients) {
				$this->flashSession->error('Penerima notifikasi belum ada.');
			} else {
				$sms->setBody($this->request->getPost('body'));
				$sms->userId = $this->currentUser->id;
				if ($sms->validation() && $sms->send($recipients)) {
					$this->flashSession->success('SMS berhasil dikirim.');
					return $this->response->redirect('/admin/sms');
				}
				$this->flashSession->error('SMS tidak terkirim, silahkan cek form dan coba lagi.');
				foreach ($sms->getMessages() as $error) {
					$this->flashSession->error($error);
				}
			}
		} else {
			foreach (User::find([$condition, 'order' => 'LOWER(name)']) as $item) {
				$recipients[] = $item;
			}
		}
		$this->view->sms    = $sms;
		$this->view->roles  = $roles;
		$this->view->users  = $recipients;
		$this->view->roleId = $roleId;
		$this->view->userId = $userId;
	}

	function recipientsAction() {
		$condition  = 'status = 1';
		$recipients = [];
		$roleId     = $this->dispatcher->getParam('role_id', 'int');
		if ($roleId && $role = Role::findFirst("name IN('Merchant', 'Buyer') AND id = {$roleId}")) {
			$condition .= " AND roleId = {$role->id}";
		}
		$result = User::find([$condition, 'columns' => 'id, COALESCE(company, name) AS name, mobilePhone', 'order' => 'LOWER(name)']);
		foreach ($result as $item) {
			$recipients[] = $item;
		}
		$this->response->setContentType('application/json', 'UTF-8');
		$this->response->setContent(json_encode($recipients));
		$this->response->send();
		exit;
	}
}