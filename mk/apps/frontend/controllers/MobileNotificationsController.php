<?php

namespace Application\Frontend\Controllers;

use Application\Models\Notification;
use Application\Models\User;
use DateTime;
use IntlDateFormatter;
use Phalcon\Paginator\Adapter\QueryBuilder;

class MobileNotificationsController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		parent::beforeExecuteRoute();
		$this->view->menu = $this->_menu('Mailbox');
	}

	function indexAction() {
		$datetimeFormatter = new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->currentDatetime->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'd MMM yyyy HH.mm'
		);
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$paginator   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['userId = ?0', 'bind' => [$this->currentUser->id], 'order' => 'id DESC'])->from(Notification::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page          = $paginator->paginate();
		$pages         = $this->_setPaginationRange($page);
		$notifications = [];
		foreach ($page->items as $item) {
			$recipients = $item->countRecipients() > 1 ? 'Semua Member' : $item->getRelated('recipients')->getFirst()->name;
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('createdAt', $datetimeFormatter->format(new DateTime($item->createdAt, $this->currentDatetime->getTimezone())));
			$item->writeAttribute('recipients', $recipients);
			$notifications[] = $item;
		}
		$this->view->notifications = $notifications;
		$this->view->pages         = $pages;
		$this->view->page          = $paginator->paginate();
	}

	function createAction() {
		$notification = new Notification;
		$users        = [];
		$recipients   = [];
		$userId       = '';
		$condition    = "merchantId = {$this->currentUser->id} AND status = 1 AND EXISTS(SELECT 1 FROM Application\Models\Device WHERE Application\Models\Device.userId = Application\Models\User.id)";
		foreach (User::find([$condition, 'columns' => 'id, COALESCE(company, name) AS name, mobilePhone', 'order' => 'LOWER(name)']) as $user) {
			$users[] = $user;
		}
		if ($this->request->isPost()) {
			$userId = $this->request->getPost('user_id');
			if ($userId) {
				$condition .= " AND id = {$userId}";
			}
			foreach (User::find($condition) as $user) {
				$recipients[] = $user;
			}
			if (!$recipients) {
				$this->flashSession->error('Penerima notifikasi belum ada.');
			} else {
				$notification->setTitle($this->request->getPost('title'));
				$notification->setMessage($this->request->getPost('message'));
				$notification->setAdminTargetUrl('/admin/notifications/');
				$notification->setMerchantTargetUrl('/notifications/');
				$notification->setOldMobileTargetUrl('#/tabs/notification/');
				$notification->setNewMobileTargetUrl('tab.notification');
				$notification->userId = $this->currentUser->id;
				if ($notification->push($recipients)) {
					$notification->setAdminTargetUrl($notification->adminTargetUrl . $notification->id);
					$notification->setMerchantTargetUrl($notification->merchantTargetUrl . $notification->id);
					$notification->setOldMobileTargetUrl($notification->oldMobileTargetUrl . $notification->id);
					$notification->update();
					$this->flashSession->success('Notifikasi berhasil dikirim.');
					return $this->response->redirect('/mobile_notifications');
				}
				$this->flashSession->error('Notifikasi tidak terkirim, silahkan cek form dan coba lagi.');
				foreach ($notification->getMessages() as $error) {
					$this->flashSession->error($error);
				}
			}
		}
		$this->view->notification = $notification;
		$this->view->users        = $users;
		$this->view->userId       = $userId;
	}
}