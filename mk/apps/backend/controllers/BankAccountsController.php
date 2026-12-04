<?php

namespace Application\Backend\Controllers;

use Application\Models\BankAccount;
use Phalcon\Paginator\Adapter\QueryBuilder;

class BankAccountsController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Options');
	}

	function indexAction() {
		$bankAccounts = [];
		$limit        = $this->config->perPage;
		$currentPage  = $this->dispatcher->getParam('page', 'int', 1);
		$offset       = ($currentPage - 1) * $limit;
		$pagination   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['order' => 'bank'])->from(BankAccount::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$bankAccounts[] = $item;
		}
		$this->view->bankAccounts = $bankAccounts;
		$this->view->pagination   = $pagination;
		$this->view->pages        = $this->_setPaginationRange($pagination);
	}

	function createAction() {
		$bankAccount = new BankAccount;
		$bankAccount->published = 0;
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($bankAccount);
			if ($bankAccount->validation() && $bankAccount->create()) {
				$this->flashSession->success('Penambahan data berhasil.');
				return $this->response->redirect('/admin/bank_accounts');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($bankAccount->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->bankAccount = $bankAccount;
	}

	function updateAction($id) {
		if (!$bankAccount = BankAccount::findFirst($id)) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->dispatcher->forward(['controller' => 'bank_accounts', 'action' => 'index']);
		}
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($bankAccount);
			if ($bankAccount->validation() && $bankAccount->update()) {
				$this->flashSession->success('Update data berhasil.');
				return $this->response->redirect('/admin/bank_accounts');
			}
			$this->flashSession->error('Penambahan data tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($bankAccount->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->bankAccount = $bankAccount;
	}

	function toggleStatusAction($id) {
		if ($this->request->isPost()) {
			if (!$bankAccount = BankAccount::findFirst($id)) {
				$this->flashSession->error('Data tidak ditemukan.');
			} else {
				$bankAccount->assign(['published' => $bankAccount->published ? 0 : 1])->update();
			}
		}
		return $this->response->redirect($this->request->getQuery('next'));
	}

	private function _assignModelAttributes(BankAccount &$bankAccount) {
		$bankAccount->assignColumns($this->request->getPost(), ['bank', 'number', 'holder', 'published']);
	}
}