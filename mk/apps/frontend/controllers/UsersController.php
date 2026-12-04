<?php

namespace Application\Frontend\Controllers;

use Application\Models\City;
use Application\Models\Province;
use Application\Models\Subdistrict;
use Application\Models\Enum\UserStatus;
use Application\Models\LoginHistory;
use Application\Models\Role;
use Application\Models\User;
use Application\Models\Village;
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder as PaginatorQueryBuilder;

class UsersController extends ControllerBase {
	function indexAction() {
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset        = ($currentPage - 1) * $limit;
		$keyword       = str_replace([':', '/'], '', (string) $this->dispatcher->getParam('keyword', 'string'));
		$status        = User::STATUS;
		$currentStatus = $this->dispatcher->getParam('status', 'int');
		if ($currentStatus === null || !array_key_exists($currentStatus, $status)) {
			$currentStatus = UserStatus::Active->value;
		}
		$builder = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.name',
				'a.address',
				'a.villageId',
				'a.mobilePhone',
				'a.email',
				'a.status',
				'a.activatedAt',
				'a.activationToken',
				'a.registrationIp',
				'a.gender',
				'a.dateOfBirth',
				'a.avatar',
				'a.thumbnails',
				'a.createdBy',
				'a.createdAt',
				'a.updatedBy',
				'a.updatedAt',
				'role'        => 'b.name',
				'village'     => 'c.name',
				'subdistrict' => 'd.name',
				'city'        => 'e.name',
				'province'    => 'f.name',
				'lastLogin'   => 'g.signInAt',
			])
			->from(['a' => User::class])
			->join(Role::class, 'a.roleId = b.id', 'b')
			->leftJoin(Village::class, 'a.villageId = c.id', 'c')
			->leftJoin(Subdistrict::class, 'c.subdistrictId = d.id', 'd')
			->leftJoin(City::class, 'd.cityId = e.id', 'e')
			->leftJoin(Province::class, 'e.provinceId = f.id', 'f')
			->leftJoin(LoginHistory::class, 'a.id = g.userId', 'g')
			->orderBy('a.id DESC')
			->where('a.merchantId = ' . $this->currentUser->id)
			->andWhere('a.status = ' . $currentStatus)
			->andWhere('NOT EXISTS(SELECT 1 FROM Application\Models\LoginHistory h WHERE g.userId = h.userId AND h.id > g.id)');
		if ($keyword) {
			$keywordPlaceholder = "%{$keyword}%";
			$builder->andWhere('a.name ILIKE ?0 OR a.mobilePhone ILIKE ?1', [
				$keywordPlaceholder,
				$keywordPlaceholder,
			]);
		}
		$paginator = new PaginatorQueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page  = $paginator->paginate();
		$pages = $this->_setPaginationRange($page);
		$users = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('status', $status[$item->status]);
			$users[] = $item;
		}
		$this->view->menu                = $this->_menu('Members');
		$this->view->users               = $users;
		$this->view->pages               = $pages;
		$this->view->page                = $paginator->paginate();
		$this->view->status              = $status;
		$this->view->currentStatus       = $currentStatus;
		$this->view->keyword             = $keyword;
		$this->view->totalUsers          = $this->db->fetchColumn("SELECT COUNT(1) FROM users WHERE merchant_id = {$this->currentUser->id}");
		$this->view->totalPendingUsers   = $this->db->fetchColumn("SELECT COUNT(1) FROM users WHERE merchant_id = {$this->currentUser->id} AND status = 0");
		$this->view->totalActiveUsers    = $this->db->fetchColumn("SELECT COUNT(1) FROM users WHERE merchant_id = {$this->currentUser->id} AND status = 1");
		$this->view->totalSuspendedUsers = $this->db->fetchColumn("SELECT COUNT(1) FROM users WHERE merchant_id = {$this->currentUser->id} AND status = -1");
	}

	function createAction() {
		$user          = new User;
		$user->deposit = 0;
		if ($this->request->isPost()) {
			$user->merchantId = $this->currentUser->id;
			$user->roleId     = Role::BUYER;
			$this->_setModelAttributes($user);
			if ($user->validation() && $user->create()) {
				$this->flashSession->success('Penambahan member berhasil.');
				return $this->response->redirect('/users?status=0');
			}
			$this->flashSession->error('Penambahan member tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($user->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareFormDatas($user);
	}

	function showAction($id) {
		$user = User::findFirst(['merchantId = ?0 AND id = ?1 AND status = 1', 'bind' => [$this->currentUser->id, $id]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/users');
		}
		$total = $this->db->fetchOne(<<<QUERY
			SELECT
				COUNT(DISTINCT a.id) AS orders,
				COUNT(DISTINCT b.id) AS pending_orders,
				COUNT(DISTINCT c.id) AS completed_orders,
				COUNT(DISTINCT d.id) AS cancelled_orders
			FROM
				orders a
				LEFT JOIN orders b ON a.buyer_id = b.buyer_id AND a.merchant_id = b.merchant_id AND b.status = 0
				LEFT JOIN orders c ON a.buyer_id = c.buyer_id AND a.merchant_id = c.merchant_id AND c.status = 1
				LEFT JOIN orders d ON a.buyer_id = d.buyer_id AND a.merchant_id = d.merchant_id AND d.status = -1
			WHERE
				a.buyer_id = ? AND a.merchant_id = ?
QUERY
			, Db::FETCH_OBJ, [$user->id, $this->currentUser->id]
		);
		if ($user->avatar) {
			$user->thumbnail = $user->getThumbnail(300, 300);
		}
		$this->view->menu      = $this->_menu('Members');
		$this->view->total     = $total;
		$this->view->user      = $user;
		$this->view->status    = User::STATUS;
		$this->view->lastLogin = LoginHistory::maximum(['userId = ?0', 'bind' => [$user->id], 'column' => 'signInAt']);
	}

	function updateAction($id) {
		$user = User::findFirst(['merchantId = ?0 AND id = ?1 AND status = 1', 'bind' => [$this->currentUser->id, $id]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/users');
		}
		if ($this->request->isPost()) {
			$this->_setModelAttributes($user);
			if ($user->validation() && $user->update()) {
				$this->flashSession->success('Update member berhasil.');
				return $this->response->redirect("/users/{$user->id}");
			}
			$this->flashSession->error('Update member tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($user->getMessages() as $error) {
				$this->flashSession->error($error);
			}
			$user->provinceId = $this->request->getPost('province_id', 'int');
			$user->cityId     = $this->request->getPost('city_id', 'int');
		}
		$this->_prepareFormDatas($user);
	}

	function deleteAvatarAction($id) {
		$user = User::findFirst(['merchantId = ?0 AND id = ?1 AND status = 1', 'bind' => [$this->currentUser->id, $id]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/users');
		}
		$user->deleteAvatar();
		return $this->response->redirect("/users/{$user->id}");
	}

	function activateAction($id) {
		$user = User::findFirst(['merchantId = ?0 AND id = ?1 AND status = 0', 'bind' => [
			$this->currentUser->id,
			$id,
		]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/users');
		}
		$user->activate();
		$this->flashSession->success('Aktivasi member berhasil.');
		return $this->response->redirect('/users?status=1#' . $user->id);
	}

	function suspendAction($id) {
		$user = User::findFirst(['merchantId = ?0 AND id = ?1 AND status = 1', 'bind' => [
			$this->currentUser->id,
			$id,
		]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/users');
		}
		$user->suspend();
		$this->flashSession->success('Member berhasil dinonaktifkan.');
		return $this->response->redirect('/users?status=-1#' . $user->id);
	}

	function reactivateAction($id) {
		$user = User::findFirst(['merchantId = ?0 AND id = ?1 AND status = -1', 'bind' => [
			$this->currentUser->id,
			$id,
		]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/users');
		}
		$user->reactivate();
		$this->flashSession->success('Member berhasil diaktifkan kembali.');
		return $this->response->redirect('/users?status=1#' . $user->id);
	}

	private function _prepareFormDatas(User $user) {
		$provinces    = [];
		$cities       = [];
		$subdistricts = [];
		$villages     = [];
		$result       = $this->db->query(<<<QUERY
			SELECT
				a.id AS province_id,
				a.name AS province_name,
				b.id AS city_id,
				CONCAT_WS(' ', b.type, b.name) AS city_name,
				c.id AS subdistrict_id,
				c.name AS subdistrict_name,
				d.id AS village_id,
				d.name AS village_name
			FROM provinces a
			JOIN cities b ON a.id = b.province_id
			JOIN subdistricts c ON b.id = c.city_id
			JOIN villages d ON c.id = d.subdistrict_id
			ORDER BY province_name, city_name, subdistrict_name, village_name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$provinces[$row->province_id] = $row->province_name;
			$cities[$row->province_id] ??= [];
			$cities[$row->province_id][$row->city_id] ??= $row->city_name;
			$subdistricts[$row->city_id] ??= [];
			$subdistricts[$row->city_id][$row->subdistrict_id] ??= $row->subdistrict_name;
			$villages[$row->subdistrict_id] ??= [];
			$villages[$row->subdistrict_id][$row->village_id] ??= $row->village_name;
		}
		$currentProvinceId               = $user->village->subdistrict->city->province->id ?? array_key_first($provinces);
		$currentCities                   = $cities[$currentProvinceId ?? ''] ?? [];
		$currentCityId                   = $user->village->subdistrict->city->id ?? array_key_first($currentCities);
		$currentSubdistricts             = $subdistricts[$currentCityId ?? ''] ?? [];
		$currentSubdistrictId            = $user->village->subdistrict->id ?? array_key_first($currentSubdistricts);
		$currentVillages                 = $villages[$currentSubdistrictId ?? ''] ?? [];
		$this->view->menu                = $this->_menu('Members');
		$this->view->user                = $user;
		$this->view->status              = User::STATUS;
		$this->view->genders             = User::GENDERS;
		$this->view->provinces           = $provinces;
		$this->view->cities              = $cities;
		$this->view->subdistricts        = $subdistricts;
		$this->view->villages            = $villages;
		$this->view->currentCities       = $currentCities;
		$this->view->currentSubdistricts = $currentSubdistricts;
		$this->view->currentVillages     = $currentVillages;
	}

	private function _setModelAttributes(&$user) {
		$villageId = $this->request->getPost('village_id', 'int');
		if ($villageId) {
			$user->village = Village::findFirst($villageId);
		}
		$user->setName($this->request->getPost('name'));
		$user->setNewPassword($this->request->getPost('new_password'));
		$user->setNewPasswordConfirmation($this->request->getPost('new_password_confirmation'));
		$user->setAddress($this->request->getPost('address'));
		$user->setMobilePhone($this->request->getPost('mobile_phone'));
		$user->setGender($this->request->getPost('gender'));
		$user->setDateOfBirth($this->request->getPost('date_of_birth'));
		$user->setNewAvatar($_FILES['new_avatar']);
	}
}