<?php

namespace Application\Frontend\Controllers;

use Application\Models\Notification;
use Application\Models\NotificationRecipient;
use DateTime;
use IntlDateFormatter;
use Phalcon\Paginator\Adapter\QueryBuilder;

class WebNotificationsController extends ControllerBase {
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
			'builder' => $this->modelsManager->createBuilder()
				->columns(['n.id', 'n.title', 'n.merchantTargetUrl', 'n.createdAt', 'r.readAt'])
				->from(['n' => Notification::class])
				->join(NotificationRecipient::class, 'r.notificationId = n.id AND r.userId = :user_id:', 'r')
				->setBindParams(['user_id' => $this->currentUser->id])
				->orderBy('n.id DESC'),
			'limit' => $limit,
			'page'  => $currentPage,
		]);
		$page          = $paginator->paginate();
		$pages         = $this->_setPaginationRange($page);
		$notifications = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('createdAt', $datetimeFormatter->format(new DateTime($item->createdAt, $this->currentDatetime->getTimezone())));
			$notifications[] = $item;
		}
		$this->view->menu          = $this->_menu('Options');
		$this->view->notifications = $notifications;
		$this->view->pages         = $pages;
		$this->view->page          = $paginator->paginate();
	}

	function updateAction($id) {
		if ($this->dispatcher->getParam('read')) {
			$notificationRecipient = NotificationRecipient::findFirst([
				'conditions' => 'userId = ?0 AND notificationId = ?1 AND readAt IS NULL',
				'bind'       => [
					$this->currentUser->id,
					$id,
				],
			]);
			if ($notificationRecipient) {
				$notificationRecipient->assign(['readAt' => $this->currentDatetime->format('Y-m-d H:i:s')])->update();
			}
		}
	}
}