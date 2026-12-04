<?php

namespace Application\Frontend\Controllers;

use Application\Models\Role;
use DateTime;
use Ds\Vector;
use IntlDateFormatter;
use Phalcon\Mvc\Controller;

class ControllerBase extends Controller {
	function beforeExecuteRoute() {
		if (!$this->currentUser) {
			$url = $this->request->getQuery('_url');
			if (!str_starts_with((string) $url, '/sessions/create')) {
				$this->response->redirect('/sessions/create' . ($url && $url != '/home' ? "?next={$url}" : ''));
				$this->response->send();
			}
			return;
		}
		if (in_array($this->currentUser->roleId, [Role::SUPER_ADMIN, Role::ADMIN])) {
			$this->response->redirect('/admin/home/route404');
			return false;
		}
		$unreadNotifications = [];
		$datetimeFormatter   = new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->currentDatetime->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'd MMM yyyy HH.mm'
		);
		$result = $this->currentUser->getRelated('notifications', [
			'conditions' => 'Application\Models\NotificationRecipient.readAt IS NULL',
			'columns'    => 'Application\Models\Notification.id, Application\Models\Notification.title, Application\Models\Notification.merchantTargetUrl, Application\Models\Notification.createdAt',
			'order'      => 'Application\Models\Notification.id DESC',
		]);
		foreach ($result as $item) {
			$item->writeAttribute('createdAt', $datetimeFormatter->format(new DateTime($item->createdAt, $this->currentDatetime->getTimezone())));
			$unreadNotifications[] = $item;
		}
		$this->view->currentUser         = $this->currentUser;
		$this->view->unreadNotifications = $unreadNotifications;
		$this->view->unreadMessages      = $this->currentUser->getRelated('messages', [
			'conditions' => 'Application\Models\MessageRecipient.readAt IS NULL',
			'columns'    => 'Application\Models\Message.id, Application\Models\Message.subject, Application\Models\Message.body',
			'order'      => 'Application\Models\Message.id DESC',
		]);
		$this->currentUser->assign(['lastSeen' => $this->currentDatetime->format('Y-m-d H:i:s')])->update();
	}

	protected function _menu(?string $expanded = null) : array {
		return [[
				'label' => 'Dashboard',
				'link'  => 'home',
				'icon'  => 'house',
			], [
				'label'     => 'Mailbox',
				'link'      => null,
				'icon'      => 'envelope',
				'expanded'  => $expanded == 'Mailbox',
				'sub_items' => [
					['label' => 'Feedbacks',         'link' => 'feedbacks'],
					['label' => 'Notifikasi Mobile', 'link' => 'mobile_notifications'],
				],
			], [
				'label'     => 'Content',
				'link'      => null,
				'icon'      => 'copy',
				'expanded'  => $expanded == 'Content',
				'sub_items' => [
					['label' => 'Content', 'link' => 'post_categories'],
					['label' => 'Banner',  'link' => 'banner_categories'],
				],
			], [
				'label'     => 'Members',
				'link'      => null,
				'icon'      => 'users',
				'expanded'  => $expanded == 'Members',
				'sub_items' => [
					['label' => 'Member List',   'link' => 'users'],
					['label' => 'Tambah Member', 'link' => 'users/create'],
				],
			], [
				'label'     => 'Products',
				'link'      => null,
				'icon'      => 'mug-hot',
				'expanded'  => $expanded == 'Products',
				'sub_items' => [
					['label' => 'Daftar Kategori Produk', 'link' => 'product_categories'],
					['label' => 'Tambah Produk',          'link' => 'products/create'],
					['label' => 'Daftar Produk',          'link' => 'products'],
					['label' => 'Group Produk',           'link' => 'product_groups'],
					['label' => 'Kupon Member',           'link' => 'coupons'],
					['label' => 'Pembayaran Deposit',     'link' => 'payments'],
				],
			], [
				'label'     => 'Order',
				'link'      => null,
				'icon'      => 'cart-shopping',
				'expanded'  => $expanded == 'Order',
				'sub_items' => [
					['label' => 'Order List', 'link' => 'orders'],
				],
			], [
				'label'     => 'Options',
				'link'      => null,
				'icon'      => 'wrench',
				'expanded'  => $expanded == 'Options',
				'sub_items' => [
					['label' => 'Area Operasional', 'link' => 'coverage_areas'],
				],
			], [
				'label' => 'Manage User',
				'link'  => 'users',
				'icon'  => 'user-plus',
			], [
				'label' => 'Logout',
				'link'  => 'sessions/delete',
				'icon'  => 'right-from-bracket',
			],
		];
	}

	protected function _setPaginationRange($page) : array {
		$pagingLimit   = 10;
		$pagingTotal   = ceil($page->last / $pagingLimit);
		$pagingCurrent = ceil($page->current / $pagingLimit);
		$start         = 1;
		$end           = $page->last;
		if ($pagingCurrent <= $pagingTotal) {
			$offset = ($pagingCurrent - 1) * $pagingLimit;
			$start  = $offset + 1;
			$end    = min($offset + $pagingLimit, $page->last);
		}
		$pages = new Vector(range($start, $end));
		if ($start > 2) {
			$pages->insert(0, $start - 1);
		}
		if ($start > 1) {
			$pages->insert(0, 1);
		}
		$next = $end + 1;
		if ($next < $page->last) {
			$pages->push($next);
		}
		if ($end < $page->last) {
			$pages->push($page->last);
		}
		return $pages->toArray();
	}
}