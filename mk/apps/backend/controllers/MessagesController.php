<?php

namespace Application\Backend\Controllers;

use Application\Models\{Message, MessageRecipient};
use Phalcon\Paginator\Adapter\QueryBuilder;

class MessagesController extends ControllerBase {
	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$keyword     = $this->request->getQuery('keyword', 'string');
		$builder     = $this->modelsManager->createBuilder()
			->from(['m' => Message::class])
			->where('EXISTS(SELECT 1 FROM Application\Models\MessageRecipient r WHERE r.messageId = m.id AND r.userId = :user_id: AND r.readAt IS NULL)', ['user_id' => $this->currentUser->id])
			->orderBy('m.id DESC');
		if ($keyword) {
			$builder->andWhere('m.subject ILIKE :keyword: OR m.body ILIKE :keyword:', ['keyword' => "%{$keyword}%"]);
		}
		$paginator = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page     = $paginator->paginate();
		$pages    = $this->_setPaginationRange($page);
		$messages = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$messages[] = $item;
		}
		$this->view->menu                = $this->_menu('Mailbox');
		$this->view->messages            = $messages;
		$this->view->pages               = $pages;
		$this->view->page                = $page;
		$this->view->keyword             = $keyword;
		$this->view->totalMessages       = $this->db->fetchColumn("SELECT COUNT(1) FROM message_recipients a JOIN messages b ON a.message_id = b.id WHERE a.user_id = {$this->currentUser->id}");
		$this->view->totalUnreadMessages = $this->db->fetchColumn("SELECT COUNT(1) FROM message_recipients a JOIN messages b ON a.message_id = b.id WHERE a.user_id = {$this->currentUser->id} AND a.read_at IS NULL");
		$this->view->totalReadMessages   = $this->db->fetchColumn("SELECT COUNT(1) FROM message_recipients a JOIN messages b ON a.message_id = b.id WHERE a.user_id = {$this->currentUser->id} AND a.read_at IS NOT NULL");
	}

	function createAction() {
		$message = new Message;
		if ($this->request->isPost()) {
			$message->setSubject($this->request->getPost('subject'));
			$message->setBody($this->request->getPost('body'));
			if ($message->validation() && $message->create()) {
				$this->flashSession->success('Pesan berhasil dikirim.');
				return $this->response->redirect('/admin/messages');
			}
			$this->flashSession->error('Pesan tidak berhasil dikirim, silahkan cek form dan coba lagi.');
			foreach ($message->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->menu    = $this->_menu('Mailbox');
		$this->view->message = $message;
	}

	function showAction($id) {
		$messageRecipient = MessageRecipient::findFirst([
			'conditions' => 'userId = ?0 AND messageId = ?1',
			'bind'       => [$this->currentUser->id, $id],
		]);
		if (!$messageRecipient) {
			$this->flashSession->error('Pesan tidak ditemukan.');
			return $this->response->redirect('/admin/messages');
		}
		if (!$messageRecipient->readAt) {
			$messageRecipient->assign(['readAt' => $this->currentDatetime->format('Y-m-d H:i:s')])->update();
		}
		$this->view->menu    = $this->_menu('Mailbox');
		$this->view->message = Message::findFirst($id);
	}

	function deleteAction($id) {
		if (!$this->request->isPost()) {
			return $this->response->redirect('/admin/messages');
		}
		$messageRecipient = MessageRecipient::findFirst([
			'conditions' => 'userId = ?0 AND messageId = ?1',
			'bind'       => [$this->currentUser->id, $id],
		]);
		if ($messageRecipient && $messageRecipient->delete()) {
			$this->flashSession->success('Pesan berhasil dihapus.');
		} else {
			$this->flashSession->error('Pesan tidak ditemukan.');
		}
		return $this->response->redirect('/admin/messages');
	}
}