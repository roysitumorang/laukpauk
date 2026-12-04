<?php

namespace Application\Api\V3\Buyer;

use Application\Models\NotificationRecipient;

class NotificationsController extends ControllerBase {
	function indexAction() {
		$notifications = [];
		$result        = $this->_currentUser->getRelated('notifications', [
			'Application\Models\NotificationRecipient.readAt IS NULL',
			'order'   => 'id DESC',
			'columns' => 'id, title',
		]);
		foreach ($result as $notification) {
			$notifications[] = $notification;
		}
		$this->_response['status']                          = 1;
		$this->_response['data']['notifications']           = $notifications;
		$this->_response['data']['total_new_notifications'] = $this->_currentUser->totalNewNotifications();
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function showAction($id) {
		try {
			$notification = $this->_currentUser->getRelated('notifications', [
				'id = ?0',
				'bind' => [$id]
			])->getFirst();
			if (!$notification) {
				throw new \Exception('Notifikasi tidak ditemukan!');
			}
			$notificationRecipient = NotificationRecipient::findFirst([
				'userId = ?0 AND notificationId = ?1 AND readAt IS NULL',
				'bind' => [
					$this->_currentUser->id,
					$notification->id,
				],
			]);
			if ($notificationRecipient) {
				$notificationRecipient->read();
			}
			$this->_response['status']               = 1;
			$this->_response['data']['notification'] = [
				'id'      => $notification->id,
				'title'   => $notification->title,
				'message' => $notification->message,
			];
			if ($notification->newMobileTargetUrl != 'tab.notification') {
				$this->_response['data']['notification']['target_url']        = $notification->newMobileTargetUrl;
				$this->_response['data']['notification']['target_parameters'] = $notification->newMobileTargetParameters;
			}
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->_response['data']['total_new_notifications'] = $this->_currentUser->totalNewNotifications();
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}
