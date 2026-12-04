<?php

namespace Application\Api\V3\Buyer;

use Application\Library\Auth\BuyerAccessToken;
use Application\Models\{Device, LoginHistory, Role, User, Village};
use Ds\Set;
use Phalcon\Db\Enum as Db;

class AccountController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		if ($this->dispatcher->getActionName() === 'update') {
			parent::beforeExecuteRoute();
		}
	}

	function createAction() {
		$deviceToken = $this->_post->device_token ?? null;
		try {
			if (!$this->request->isPost()) {
				throw new \Exception('Request tidak valid!');
			}
			$user = new User;
			if (($villageId = filter_var($this->_post->village_id, FILTER_VALIDATE_INT)) && ($village = Village::findFirst($villageId))) {
				$user->villageId     = $village->id;
				$user->subdistrictId = $village->subdistrictId;
			}
			$user->setName($this->_post->name);
			$user->setNewPassword($this->_post->new_password);
			$user->setNewPasswordConfirmation($this->_post->new_password);
			$user->setMobilePhone($this->_post->mobile_phone);
			$user->setDeposit(0);
			$user->roleId = Role::BUYER;
			if ($deviceToken && strlen($deviceToken) > 36) {
				$oldOwner = User::findFirstByDeviceToken($deviceToken);
				if ($oldOwner) {
					$oldOwner->assign(['deviceToken' => null])->update();
				}
				$user->setDeviceToken($deviceToken);
			}
			if (!$user->validation() || !$user->create()) {
				$errors = new Set;
				foreach ($user->getMessages() as $error) {
					if ($error->getField() != 'newPasswordConfirmation') {
						$errors->add($error->getMessage());
					}
				}
				throw new \Exception($errors->join('<br>'));
			}
			if ($deviceToken && strlen($deviceToken) === 36 && !$user->deviceToken) {
				$device = Device::findFirstByToken($deviceToken);
				if (!$device) {
					$device            = new Device;
					$device->user      = $user;
					$device->token     = $deviceToken;
					$device->createdBy = $user->id;
					$device->create();
				} else {
					$device->user      = $user;
					$device->updatedBy = $user->id;
					$device->update();
				}
			}
			$this->_response['status']                   = 1;
			$this->_response['data']['activation_token'] = $user->activationToken;
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function activateAction($activationToken) {
		try {
			if (!$this->request->isPost()) {
				throw new \Exception('Request tidak valid!');
			}
			if (!$user = User::findFirst(['status = 0 AND roleId = ?0 AND activationToken = ?1', 'bind' => [Role::BUYER, $activationToken]])) {
				throw new \Exception('Token aktivasi tidak valid!');
			}
			$user->activate();
			$currentUser = [
				'id'           => $user->id,
				'name'         => $user->name,
				'role'         => $user->role->name,
				'mobile_phone' => $user->mobilePhone,
				'address'      => $user->address,
				'village'      => [
					'id'   => $user->village->id,
					'name' => $user->village->name,
				],
				'subdistrict'  => [
					'id'   => $user->village->subdistrict->id,
					'name' => $user->village->subdistrict->name,
				],
				'city'         => [
					'id'   => $user->village->subdistrict->city->id,
					'name' => $user->village->subdistrict->city->name,
				],
				'province'     => [
					'id'   => $user->village->subdistrict->city->province->id,
					'name' => $user->village->subdistrict->city->province->name,
				],
			];
			$payload                                 = ['api_key' => $user->apiKey];
			$this->_response['status']               = 1;
			$this->_response['message']              = 'Aktivasi account berhasil!';
			$this->_response['data']['access_token'] = new BuyerAccessToken($this->config->encryptionKey)->issue($payload);
			$this->_response['data']['current_user'] = $currentUser;
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function updateAction() {
		$deviceToken = $this->_post->device_token ?? null;
		try {
			if ($this->request->isOptions()) {
				$provinces    = [];
				$cities       = [];
				$subdistricts = [];
				$villages     = [];
				$result       = $this->db->query(<<<QUERY
					SELECT
						a.id,
						a.name
					FROM
						provinces a
						JOIN cities b ON a.id = b.province_id
						JOIN subdistricts c ON b.id = c.city_id
						JOIN villages d ON c.id = d.subdistrict_id
						JOIN coverage_area e ON d.id = e.village_id
						JOIN users f ON e.user_id = f.id
					GROUP BY a.id
					ORDER BY a.name
QUERY
				);
				$result->setFetchMode(Db::FETCH_OBJ);
				while ($row = $result->fetch()) {
					$provinces[] = $row;
				}
				$result = $this->db->query(<<<QUERY
					SELECT
						b.id,
						CONCAT_WS(' ', b.type, b.name) AS name
					FROM
						cities b
						JOIN subdistricts c ON b.id = c.city_id
						JOIN villages d ON c.id = d.subdistrict_id
						JOIN coverage_area e ON d.id = e.village_id
						JOIN users f ON e.user_id = f.id
					GROUP BY b.id
					ORDER BY name
QUERY
				);
				$result->setFetchMode(Db::FETCH_OBJ);
				while ($row = $result->fetch()) {
					$cities[] = $row;
				}
				$result = $this->db->query(<<<QUERY
					SELECT
						c.id,
						c.name
					FROM
						subdistricts c
						JOIN villages d ON c.id = d.subdistrict_id
						JOIN coverage_area e ON d.id = e.village_id
						JOIN users f ON e.user_id = f.id
					GROUP BY c.id
					ORDER BY c.name
QUERY
				);
				$result->setFetchMode(Db::FETCH_OBJ);
				while ($row = $result->fetch()) {
					$subdistricts[] = $row;
				}
				$result = $this->db->query(<<<QUERY
					SELECT
						d.id,
						d.name
					FROM
						subdistricts c
						JOIN villages d ON c.id = d.subdistrict_id
						JOIN coverage_area e ON d.id = e.village_id
						JOIN users f ON e.user_id = f.id
					WHERE
						c.id = {$this->_currentUser->village->subdistrictId}
					GROUP BY d.id
					ORDER BY d.name
QUERY
				);
				$result->setFetchMode(Db::FETCH_OBJ);
				while ($row = $result->fetch()) {
					$villages[] = $row;
				}
				$this->_response['status']               = 1;
				$this->_response['data']['provinces']    = $provinces;
				$this->_response['data']['cities']       = $cities;
				$this->_response['data']['subdistricts'] = $subdistricts;
				$this->_response['data']['villages']     = $villages;
				throw new \Exception;
			}
			if (($villageId = filter_var($this->_post->village_id, FILTER_VALIDATE_INT)) && ($village = Village::findFirst($villageId))) {
				$this->_currentUser->villageId     = $village->id;
				$this->_currentUser->subdistrictId = $village->subdistrictId;
			}
			$this->_currentUser->setName($this->_post->name);
			$this->_currentUser->setMobilePhone($this->_post->mobile_phone);
			$this->_currentUser->setAddress($this->_post->address);
			if (!$this->_currentUser->validation() || !$this->_currentUser->update()) {
				$errors = new Set;
				foreach ($this->_currentUser->getMessages() as $error) {
					$errors->add($error->getMessage());
				}
				throw new \Exception($errors->join('<br>'));
			}
			if ($deviceToken) {
				if (strlen($deviceToken) === 36 && !$this->_currentUser->deviceToken) {
					$device = Device::findFirstByToken($deviceToken);
					if (!$device) {
						$device            = new Device;
						$device->user      = $this->_currentUser;
						$device->token     = $deviceToken;
						$device->createdBy = $this->_currentUser->id;
						$device->create();
					} else {
						$device->user      = $this->_currentUser;
						$device->updatedBy = $this->_currentUser->id;
						$device->update();
					}
				} else if ($deviceToken != $this->_currentUser->deviceToken) {
					$oldOwner = User::findFirst(['id != ?0 AND deviceToken = ?1', 'bind' => [$this->_currentUser->id, $deviceToken]]);
					if ($oldOwner) {
						$oldOwner->assign(['deviceToken' => null])->update();
					}
					$this->_currentUser->assign(['deviceToken' => $deviceToken])->update();
					$this->_currentUser->getDevices()->delete();
				}
			}
			$currentUser = [
				'id'           => $this->_currentUser->id,
				'name'         => $this->_currentUser->name,
				'role'         => $this->_currentUser->role->name,
				'mobile_phone' => $this->_currentUser->mobilePhone,
				'address'      => $this->_currentUser->address,
				'village'      => [
					'id'   => $this->_currentUser->village->id,
					'name' => $this->_currentUser->village->name,
				],
				'subdistrict'  => [
					'id'   => $this->_currentUser->village->subdistrict->id,
					'name' => $this->_currentUser->village->subdistrict->name,
				],
				'city'         => [
					'id'   => $this->_currentUser->village->subdistrict->city->id,
					'name' => $this->_currentUser->village->subdistrict->city->name,
				],
				'province'     => [
					'id'   => $this->_currentUser->village->subdistrict->city->province->id,
					'name' => $this->_currentUser->village->subdistrict->city->province->name,
				],
			];
			$this->_response['status']               = 1;
			$this->_response['message']              = 'Update profil berhasil!';
			$this->_response['data']['current_user'] = $currentUser;
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function authorizeAction() {
		$deviceToken = $this->_post->device_token ?? null;
		try {
			$errors = new Set;
			if (!$this->_post->mobile_phone) {
				$errors->add('nomor HP harus diisi');
			}
			if (!$this->_post->password) {
				$errors->add('password harus diisi');
			}
			if (!$errors->isEmpty()) {
				throw new \Exception($errors->join('<br>'));
			}
			$user = User::findFirst(['status = 1 AND roleId = ?0 AND mobilePhone = ?1', 'bind' => [Role::BUYER, $this->_post->mobile_phone]]);
			if (!$user || !$user->verifyPassword($this->_post->password ?? null)) {
				throw new \Exception('Nomor HP dan/atau password salah!');
			}
			if ($deviceToken) {
				if (strlen($deviceToken) === 36 && !$user->deviceToken) {
					$device = Device::findFirstByToken($deviceToken);
					if (!$device) {
						$device            = new Device;
						$device->user      = $user;
						$device->token     = $deviceToken;
						$device->createdBy = $user->id;
						$device->create();
					} else if ($device->userId != $user->id) {
						$device->user      = $user;
						$device->updatedBy = $user->id;
						$device->update();
					}
				} else if ($deviceToken != $user->deviceToken) {
					$oldOwner = User::findFirst(['id != ?0 AND deviceToken = ?1', 'bind' => [$user->id, $deviceToken]]);
					if ($oldOwner) {
						$oldOwner->assign(['deviceToken' => null])->update();
					}
					$user->assign(['deviceToken' => $deviceToken])->update();
					$user->getDevices()->delete();
				}
			}
			$loginHistory         = new LoginHistory;
			$loginHistory->userId = $user->id;
			$loginHistory->create();
			$currentUser = [
				'id'           => $user->id,
				'name'         => $user->name,
				'role'         => $user->role->name,
				'mobile_phone' => $user->mobilePhone,
				'address'      => $user->address,
				'village'      => [
					'id'   => $user->village->id,
					'name' => $user->village->name,
				],
				'subdistrict'  => [
					'id'   => $user->village->subdistrict->id,
					'name' => $user->village->subdistrict->name,
				],
				'city'         => [
					'id'   => $user->village->subdistrict->city->id,
					'name' => $user->village->subdistrict->city->name,
				],
				'province'     => [
					'id'   => $user->village->subdistrict->city->province->id,
					'name' => $user->village->subdistrict->city->province->name,
				],
			];
			$payload                                 = ['api_key' => $user->apiKey];
			$this->_response['status']               = 1;
			$this->_response['data']['access_token'] = new BuyerAccessToken($this->config->encryptionKey)->issue($payload);
			$this->_response['data']['current_user'] = $currentUser;
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function provincesAction() {
		$provinces = [];
		$result    = $this->db->query(<<<QUERY
			SELECT
				a.id,
				a.name
			FROM
				provinces a
				JOIN cities b ON a.id = b.province_id
				JOIN subdistricts c ON b.id = c.city_id
				JOIN villages d ON c.id = d.subdistrict_id
				JOIN coverage_area e ON d.id = e.village_id
				JOIN users f ON e.user_id = f.id
			GROUP BY a.id
			ORDER BY a.name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$provinces[] = $row;
		}
		$this->_response['status']            = 1;
		$this->_response['data']['provinces'] = $provinces;
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function citiesAction($id) {
		$cities = [];
		$result = $this->db->query(<<<QUERY
			SELECT
				b.id,
				CONCAT_WS(' ', b.type, b.name) AS name
			FROM
				provinces a
				JOIN cities b ON a.id = b.province_id
				JOIN subdistricts c ON b.id = c.city_id
				JOIN villages d ON c.id = d.subdistrict_id
				JOIN coverage_area e ON d.id = e.village_id
				JOIN users f ON e.user_id = f.id
			WHERE a.id = {$id}
			GROUP BY b.id
			ORDER BY name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$cities[] = $row;
		}
		$this->_response['status']         = 1;
		$this->_response['data']['cities'] = $cities;
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function subdistrictsAction($id) {
		$subdistricts = [];
		$result       = $this->db->query(<<<QUERY
			SELECT
				c.id,
				c.name
			FROM
				cities b
				JOIN subdistricts c ON b.id = c.city_id
				JOIN villages d ON c.id = d.subdistrict_id
				JOIN coverage_area e ON d.id = e.village_id
				JOIN users f ON e.user_id = f.id
			WHERE b.id = {$id}
			GROUP BY c.id
			ORDER BY c.name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$subdistricts[] = $row;
		}
		$this->_response['status']               = 1;
		$this->_response['data']['subdistricts'] = $subdistricts;
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function villagesAction($id) {
		$villages = [];
		$result   = $this->db->query(<<<QUERY
			SELECT
				d.id,
				d.name
			FROM
				subdistricts c
				JOIN villages d ON c.id = d.subdistrict_id
				JOIN coverage_area e ON d.id = e.village_id
				JOIN users f ON e.user_id = f.id
			WHERE c.id = {$id}
			GROUP BY d.id
			ORDER BY d.name
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			$villages[] = $row;
		}
		$this->_response['status']           = 1;
		$this->_response['data']['villages'] = $villages;
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}
