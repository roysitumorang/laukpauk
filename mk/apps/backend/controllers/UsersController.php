<?php

namespace Application\Backend\Controllers;

use Application\Models\Enum\UserStatus;
use Application\Models\{City, LoginHistory, Province, Role, Subdistrict, User, Village};
use Phalcon\Db\Enum as Db;
use Phalcon\Paginator\Adapter\QueryBuilder;

class UsersController extends ControllerBase {
	function indexAction() {
		$limit         = $this->config->perPage;
		$currentPage   = $this->dispatcher->getParam('page', 'int', 1);
		$offset        = ($currentPage - 1) * $limit;
		$users         = [];
		$userStatus    = User::STATUS;
		$keyword       = strtr((string) $this->dispatcher->getParam('keyword', 'string'), [':' => '', '/' => '']);
		$currentRole   = $this->dispatcher->getParam('role_id', 'int', null);
		$currentStatus = $this->dispatcher->getParam('status', 'int', UserStatus::Active->value);
		$builder       = $this->modelsManager->createBuilder()
			->columns([
				'a.id',
				'a.apiKey',
				'a.name',
				'a.email',
				'a.password',
				'a.address',
				'a.villageId',
				'a.mobilePhone',
				'a.status',
				'a.activatedAt',
				'a.activationToken',
				'a.passwordResetToken',
				'a.deposit',
				'a.company',
				'a.registrationIp',
				'a.gender',
				'a.dateOfBirth',
				'a.avatar',
				'a.thumbnails',
				'a.openOnSunday',
				'a.openOnMonday',
				'a.openOnTuesday',
				'a.openOnWednesday',
				'a.openOnThursday',
				'a.openOnFriday',
				'a.openOnSaturday',
				'a.businessOpeningHour',
				'a.businessClosingHour',
				'a.latitude',
				'a.longitude',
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
			->where('a.status = :status:', ['status' => $currentStatus])
			->andWhere('NOT EXISTS(SELECT 1 FROM Application\Models\LoginHistory h WHERE g.userId = h.userId AND h.id > g.id)');
		if ($currentRole) {
			$builder->andWhere('a.roleId = :role_id:', ['role_id' => $currentRole]);
		}
		if ($keyword) {
			$builder->andWhere('a.name ILIKE :keyword: OR a.company ILIKE :keyword: OR a.mobilePhone ILIKE :keyword:', [
				'keyword' => "%{$keyword}%",
			]);
		}
		$pagination = new QueryBuilder([
			'builder' => $builder,
			'limit'   => $limit,
			'page'    => $currentPage,
		])->paginate();
		foreach ($pagination->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$item->writeAttribute('status', $userStatus[$item->status]);
			$users[] = $item;
		}
		asort($userStatus);
		$this->view->setVars([
			'menu'                => $this->_menu('Members'),
			'users'               => $users,
			'pages'               => $this->_setPaginationRange($pagination),
			'pagination'          => $pagination,
			'userStatus'          => $userStatus,
			'currentStatus'       => $currentStatus,
			'roles'               => Role::find(['id > 1', 'order' => 'name']),
			'currentRole'         => $currentRole,
			'keyword'             => $keyword,
			'totalUsers'          => User::count(),
			'totalPendingUsers'   => User::count('status = 0'),
			'totalActiveUsers'    => User::count('status = 1'),
			'totalSuspendedUsers' => User::count('status = -1'),
		]);
	}

	function createAction() {
		$user          = new User;
		$user->deposit = 0;
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($user);
			if ($user->validation() && $user->create()) {
				$this->flashSession->success('Penambahan member berhasil.');
				return $this->response->redirect('/admin/users/index/status:0');
			}
			$this->flashSession->error('Penambahan member tidak berhasil, silahkan cek form dan coba lagi.');
			foreach ($user->getMessages() as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->_prepareFormDatas($user);
	}

	function showAction($id) {
		$user = User::findFirst(['id = ?0 AND status = 1', 'bind' => [$id]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/admin/users');
		}
		$total = [];
		if ($user->roleId == Role::BUYER) {
			$total = [
				'orders'           => $user->countBuyerOrders(),
				'pending_orders'   => $user->countBuyerOrders('status = 0'),
				'completed_orders' => $user->countBuyerOrders('status = 1'),
				'cancelled_orders' => $user->countBuyerOrders('status = -1'),
			];
		} else if ($user->roleId == Role::MERCHANT) {
			$total = [
				'orders'           => $user->countMerchantOrders(),
				'pending_orders'   => $user->countMerchantOrders('status = 0'),
				'completed_orders' => $user->countMerchantOrders('status = 1'),
				'cancelled_orders' => $user->countMerchantOrders('status = -1'),
			];
			$this->view->setVars([
				'totalProducts'      => $user->countProducts(),
				'totalCoverageAreas' => $user->countCoverageAreas(),
			]);
		}
		if ($user->avatar) {
			$user->thumbnail = $user->getThumbnail(300, 300);
		}
		$this->view->setVars([
			'menu'      => $this->_menu('Members'),
			'user'      => $user,
			'status'    => User::STATUS,
			'lastLogin' => LoginHistory::maximum(['userId = ?0', 'bind' => [$user->id], 'column' => 'signInAt']),
			'total'     => $total,
		]);
	}

	function updateAction($id) {
		$user = User::findFirst(['id = ?0 AND status = 1', 'bind' => [$id]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/admin/users');
		}
		if ($this->request->isPost()) {
			$this->_assignModelAttributes($user);
			if ($user->validation() && $user->update()) {
				$this->flashSession->success('Update member berhasil.');
				return $this->response->redirect("/admin/users/{$user->id}");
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
		$user = User::findFirst(['id = ?0 AND status = 1', 'bind' => [$id]]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/admin/users');
		}
		$user->deleteAvatar();
		return $this->response->redirect("/admin/users/{$user->id}");
	}

	function activateAction($id) {
		$user = User::findFirst([
			'id = ?0 AND status = ?1',
			'bind' => [
				$id,
				UserStatus::Hold->value,
			]
		]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/admin/users');
		}
		$user->activate();
		$this->flashSession->success('Aktivasi member berhasil.');
		return $this->response->redirect('/admin/users/index/status:1#' . $user->id);
	}

	function suspendAction($id) {
		$user = User::findFirst([
			'id = ?0 AND status = ?1',
			'bind' => [
				$id,
				UserStatus::Active->value,
			]
		]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/admin/users');
		}
		$user->suspend();
		$this->flashSession->success('Member berhasil dinonaktifkan.');
		return $this->response->redirect('/admin/users/index/status:-1#' . $user->id);
	}

	function reactivateAction($id) {
		$user = User::findFirst([
			'id = ?0 AND status = ?1',
			'bind' => [
				$id,
				UserStatus::Suspended->value,
			]
		]);
		if (!$user) {
			$this->flashSession->error('Data tidak ditemukan.');
			return $this->response->redirect('/admin/users');
		}
		$user->reactivate();
		$this->flashSession->success('Member berhasil diaktifkan kembali.');
		return $this->response->redirect('/admin/users/index/status:1#' . $user->id);
	}

	function excelAction() {
		$this->response->setHeader('Cache-Control', 'must-revalidate, post-check=0, pre-check=0');
		$this->response->setHeader('Content-Type', 'application/octet-stream');
		$this->response->setHeader('Content-Disposition', 'attachment; filename=users.csv');
		$output = fopen('php://output', 'w');
		foreach (User::find(['status = 1', 'columns' => 'name, mobilePhone', 'order' => 'name']) as $user) {
			fputs($output, sprintf('"%s","","%s"' . "\r\n", strtr($user->name, '"', '\"'), preg_replace('/[^\d]+/', '', $user->mobilePhone)));
		}
		fclose($output);
		$this->response->send();
		exit;
	}

	function citiesAction($provinceId) {
		$cities = [];
		$result = $this->db->query(<<<QUERY
			SELECT
				a.id,
				CONCAT_WS(' ', a.type, a.name) AS name
			FROM
				cities a
				JOIN subdistricts b ON a.id = b.city_id
				JOIN villages c ON b.id = c.subdistrict_id
			WHERE
				a.province_id = {$provinceId}
			GROUP BY a.id
			ORDER BY name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$cities[] = $row;
		}
		$this->response->setJsonContent($cities, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function subdistrictsAction($cityId) {
		$subdistricts = [];
		$result       = $this->db->query(<<<QUERY
			SELECT
				a.id,
				a.name
			FROM
				subdistricts a
				JOIN villages b ON a.id = b.subdistrict_id
			WHERE
				a.city_id = {$cityId}
			GROUP BY a.id
			ORDER BY a.name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$subdistricts[] = $row;
		}
		$this->response->setJsonContent($subdistricts, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function villagesAction($subdistrictId) {
		$villages = [];
		$result   = $this->db->query(<<<QUERY
			SELECT
				id,
				name
			FROM
				villages
			WHERE
				subdistrict_id = {$subdistrictId}
			ORDER BY name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$villages[] = $row;
		}
		$this->response->setJsonContent($villages, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	private function _prepareFormDatas(User $user) {
		$provinces     = [];
		$cities        = [];
		$subdistricts  = [];
		$villages      = [];
		$businessHours = [];
		$result        = $this->db->query(<<<QUERY
			SELECT
				a.id,
				a.name
			FROM
				provinces a
				JOIN cities b ON a.id = b.province_id
				JOIN subdistricts c ON b.id = c.city_id
				JOIN villages d ON c.id = d.subdistrict_id
			GROUP BY a.id
			ORDER BY a.name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$provinces[$row->id] = $row->name;
		}
		if ($provinceId = $this->request->getPost('province_id', 'int', $user->village?->subdistrict?->city?->provinceId)) {
			$result = $this->db->query(<<<QUERY
				SELECT
					a.id,
					CONCAT_WS(' ', a.type, a.name) AS name
				FROM
					cities a
					JOIN subdistricts b ON a.id = b.city_id
					JOIN villages c ON b.id = c.subdistrict_id
				WHERE a.province_id = {$provinceId}
				GROUP BY a.id
				ORDER BY name
QUERY
			);
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($row = $result->fetch()) {
				$cities[$row->id] = $row->name;
			}
		}
		if ($cityId = $this->request->getPost('city_id', 'int', $user->village?->subdistrict?->cityId)) {
			$result  = $this->db->query(<<<QUERY
				SELECT
					a.id,
					a.name
				FROM
					subdistricts a
					JOIN villages b ON a.id = b.subdistrict_id
				WHERE a.city_id = {$cityId}
				GROUP BY a.id
				ORDER BY a.name
QUERY
			);
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($row = $result->fetch()) {
				$subdistricts[$row->id] = $row->name;
			}
		}
		if ($subdistrictId = $this->request->getPost('subdistrict_id', 'int', $user->village?->subdistrictId)) {
			$result = $this->db->query(<<<QUERY
				SELECT
					id,
					name
				FROM
					villages
				WHERE subdistrict_id = {$subdistrictId}
				ORDER BY name
QUERY
			);
			$result->setFetchMode(Db::FETCH_OBJ);
			while ($row = $result->fetch()) {
				$villages[$row->id] = $row->name;
			}
		}
		foreach (range(User::BUSINESS_HOURS['opening'], User::BUSINESS_HOURS['closing']) as $hour) {
			$businessHours[$hour] = ($hour < 10 ? '0' . $hour : $hour) . ':00';
		}
		$this->view->setVars([
			'menu'          => $this->_menu('Members'),
			'user'          => $user,
			'status'        => User::STATUS,
			'genders'       => User::GENDERS,
			'businessHours' => $businessHours,
			'provinces'     => $provinces,
			'cities'        => $cities,
			'subdistricts'  => $subdistricts,
			'villages'      => $villages,
			'provinceId'    => $provinceId,
			'cityId'        => $cityId,
			'subdistrictId' => $subdistrictId,
			'roles'         => Role::find([
				'id IN ({ids:array})',
				'bind'  => ['ids' => [Role::ADMIN, Role::MERCHANT, Role::BUYER]],
				'order' => 'name',
			]),
		]);
	}

	private function _assignModelAttributes(User &$user) {
		if (($villageId = $this->request->getPost('village_id', 'int')) && ($village = Village::findFirst($villageId))) {
			$user->villageId     = $village->id;
			$user->subdistrictId = $village->subdistrictId;
		}
		if (($roleId = $this->request->getPost('role_id', 'int')) && Role::count(['id = ?0', 'bind' => [$roleId]])) {
			$user->roleId = $roleId;
		}
		$user->assignColumns($this->request->getPost(), [
			'minimumPurchase',
			'adminFee',
			'accumulationDivisor',
			'name',
			'email',
			'address',
			'mobilePhone',
			'company',
			'gender',
			'dateOfBirth',
			'openOnSunday',
			'openOnMonday',
			'openOnTuesday',
			'openOnWednesday',
			'openOnThursday',
			'openOnFriday',
			'openOnSaturday',
			'businessOpeningHour',
			'businessClosingHour',
			'merchantNote',
		]);
		if ($user->roleId == Role::MERCHANT) {
			$user->assignColumns($this->request->getPost(), [
				'deposit',
				'deliveryHours',
				'deliveryMaxDistance',
				'deliveryFreeDistance',
				'deliveryRate',
			]);
		}
		$user->setNewPassword($this->request->getPost('new_password'));
		$user->setNewPasswordConfirmation($this->request->getPost('new_password_confirmation'));
		if ($this->request->hasFiles()) {
			$user->setNewAvatar(array_find($this->request->getUploadedFiles(), fn($file) => $file->getKey() == 'new_avatar'));
		}
	}
}