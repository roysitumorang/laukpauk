<?php

namespace Application\Api\V3\Merchant;

use Application\Models\Device;
use Application\Models\LoginHistory;
use Application\Models\Role;
use Application\Models\User;
use Application\Models\Village;
use Ds\Set;
use Exception;
use Phalcon\Db\Enum as Db;
use stdClass;

class AccountController extends ControllerBase {
	function updateAction() {
		$deviceToken = $this->post->device_token ?? null;
		try {
			if ($this->request->isOptions()) {
				$businessHours = new stdClass;
				$provinces     = [];
				$cities        = [];
				$subdistricts  = [];
				$villages      = [];
				foreach (range(User::BUSINESS_HOURS['opening'], User::BUSINESS_HOURS['closing']) as $hour) {
					$businessHours->$hour = ($hour < 10 ? '0' . $hour : $hour) . ':00';
				}
				$result = $this->db->query(<<<QUERY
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
					WHERE e.user_id = {$this->currentUser->id}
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
					WHERE e.user_id = {$this->currentUser->id}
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
					WHERE e.user_id = {$this->currentUser->id}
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
						e.user_id = {$this->currentUser->id} AND
						c.id = {$this->currentUser->village->subdistrict->id}
					GROUP BY d.id
					ORDER BY d.name
QUERY
				);
				$result->setFetchMode(Db::FETCH_OBJ);
				while ($row = $result->fetch()) {
					$villages[] = $row;
				}
				$this->_response['status']                 = 1;
				$this->_response['data']['business_hours'] = $businessHours;
				$this->_response['data']['provinces']      = $provinces;
				$this->_response['data']['cities']         = $cities;
				$this->_response['data']['subdistricts']   = $subdistricts;
				$this->_response['data']['villages']       = $villages;
				$this->_response['data']['current_user']   = [
					'id'                    => $this->currentUser->id,
					'name'                  => $this->currentUser->name,
					'role'                  => $this->currentUser->role->name,
					'mobile_phone'          => $this->currentUser->mobilePhone,
					'address'               => $this->currentUser->address,
					'village_id'            => $this->currentUser->village->id,
					'subdistrict_id'        => $this->currentUser->village->subdistrict->id,
					'city_id'               => $this->currentUser->village->subdistrict->city->id,
					'province_id'           => $this->currentUser->village->subdistrict->city->province->id,
					'open_on_sunday'        => $this->currentUser->openOnSunday,
					'open_on_monday'        => $this->currentUser->openOnMonday,
					'open_on_tuesday'       => $this->currentUser->openOnTuesday,
					'open_on_wednesday'     => $this->currentUser->openOnWednesday,
					'open_on_thursday'      => $this->currentUser->openOnThursday,
					'open_on_friday'        => $this->currentUser->openOnFriday,
					'open_on_saturday'      => $this->currentUser->openOnSaturday,
					'business_opening_hour' => strval($this->currentUser->businessOpeningHour),
					'business_closing_hour' => strval($this->currentUser->businessClosingHour),
					'merchant_note'         => $this->currentUser->merchantNote,
					'minimum_purchase'      => $this->currentUser->minimumPurchase,
					'delivery_hours'        => array_fill_keys($this->currentUser->deliveryHours ?: range($this->currentUser->businessOpeningHour, $this->currentUser->businessClosingHour), 1),
				];
				throw new Exception;
			}
			if (($villageId = filter_var($this->post->village_id, FILTER_VALIDATE_INT)) && ($village = Village::findFirst($villageId))) {
				$this->currentUser->villageId     = $village->id;
				$this->currentUser->subdistrictId = $village->subdistrictId;
			}
			$this->currentUser->setName($this->post->name);
			$this->currentUser->setMobilePhone($this->post->mobile_phone);
			$this->currentUser->setAddress($this->post->address);
			$this->currentUser->setBusinessOpeningHour($this->post->business_opening_hour);
			$this->currentUser->setBusinessClosingHour($this->post->business_closing_hour);
			$this->currentUser->setOpenOnSunday($this->post->open_on_sunday);
			$this->currentUser->setOpenOnMonday($this->post->open_on_monday);
			$this->currentUser->setOpenOnTuesday($this->post->open_on_tuesday);
			$this->currentUser->setOpenOnWednesday($this->post->open_on_wednesday);
			$this->currentUser->setOpenOnThursday($this->post->open_on_thursday);
			$this->currentUser->setOpenOnFriday($this->post->open_on_friday);
			$this->currentUser->setOpenOnSaturday($this->post->open_on_saturday);
			$this->currentUser->setMinimumPurchase($this->post->minimum_purchase);
			$this->currentUser->setDeliveryHours($this->post->delivery_hours);
			$this->currentUser->setMerchantNote($this->post->merchant_note);
			if (!$this->currentUser->validation() || !$this->currentUser->update()) {
				$errors = new Set;
				foreach ($this->currentUser->getMessages() as $error) {
					$errors->add($error->getMessage());
				}
				throw new Exception($errors->join('<br>'));
			}
			if ($deviceToken) {
				if (strlen($deviceToken) === 36 && !$this->currentUser->deviceToken) {
					$device = Device::findFirstByToken($deviceToken);
					if (!$device) {
						$device            = new Device;
						$device->userId    = $this->currentUser->id;
						$device->token     = $deviceToken;
						$device->createdBy = $this->currentUser->id;
						$device->create();
					} else {
						$device->userId    = $this->currentUser->id;
						$device->updatedBy = $this->currentUser->id;
						$device->update();
					}
				} else if ($deviceToken != $this->currentUser->deviceToken) {
					$oldOwner = User::findFirstByDeviceToken($deviceToken);
					if ($oldOwner) {
						$oldOwner->assign(['deviceToken' => null])->update();
					}
					$this->currentUser->assign(['deviceToken' => $deviceToken])->update();
					$this->currentUser->getDevices()->delete();
				}
			}
			$this->_response['status']               = 1;
			$this->_response['data']['current_user'] = [
				'id'           => $this->currentUser->id,
				'name'         => $this->currentUser->name,
				'role'         => $this->currentUser->role->name,
				'mobile_phone' => $this->currentUser->mobilePhone,
				'address'      => $this->currentUser->address,
				'village'      => [
					'id'   => $this->currentUser->village->id,
					'name' => $this->currentUser->village->name,
				],
				'subdistrict'  => [
					'id'   => $this->currentUser->village->subdistrict->id,
					'name' => $this->currentUser->village->subdistrict->name,
				],
				'city'         => [
					'id'   => $this->currentUser->village->subdistrict->city->id,
					'name' => $this->currentUser->village->subdistrict->city->name,
				],
				'province'     => [
					'id'   => $this->currentUser->village->subdistrict->city->province->id,
					'name' => $this->currentUser->village->subdistrict->city->province->name,
				],
				'open_on_sunday'        => $this->currentUser->openOnSunday,
				'open_on_monday'        => $this->currentUser->openOnMonday,
				'open_on_tuesday'       => $this->currentUser->openOnTuesday,
				'open_on_wednesday'     => $this->currentUser->openOnWednesday,
				'open_on_thursday'      => $this->currentUser->openOnThursday,
				'open_on_friday'        => $this->currentUser->openOnFriday,
				'open_on_saturday'      => $this->currentUser->openOnSaturday,
				'business_opening_hour' => strval($this->currentUser->businessOpeningHour),
				'business_closing_hour' => strval($this->currentUser->businessClosingHour),
				'merchant_note'         => $this->currentUser->merchantNote,
				'minimum_purchase'      => $this->currentUser->minimumPurchase,
				'delivery_hours'        => array_fill_keys($this->currentUser->deliveryHours ?: range($this->currentUser->businessOpeningHour, $this->currentUser->businessClosingHour), 1),
			];
			throw new Exception('Update profil berhasil!');
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function authorizeAction() {
		$deviceToken = $this->post->device_token ?? null;
		try {
			if (!$this->request->isPost()) {
				throw new Exception('Request tidak valid!');
			}
			$errors = new Set;
			if (!$this->post->mobile_phone) {
				$errors->add('nomor HP harus diisi');
			}
			if (!$this->post->password) {
				$errors->add('password harus diisi');
			}
			if (!$errors->isEmpty()) {
				throw new Exception($errors->join('<br>'));
			}
			$user = User::findFirst(['status = 1 AND roleId = ?0 AND mobilePhone = ?1', 'bind' => [Role::MERCHANT, $this->post->mobile_phone]]);
			if (!$user || !$user->verifyPassword($this->post->password ?? null)) {
				$this->_response['message'] = 'Nomor HP dan/atau password salah!';
				$this->response->setJsonContent($this->_response);
				return $this->response;
			}
			if ($deviceToken) {
				if (strlen($deviceToken) === 36 && !$user->deviceToken) {
					$device = Device::findFirstByToken($deviceToken);
					if (!$device) {
						$device            = new Device;
						$device->token     = $deviceToken;
						$device->userId    = $user->id;
						$device->createdBy = $user->id;
						$device->create();
					} else if ($device->userId != $user->id) {
						$device->userId    = $user->id;
						$device->updatedBy = $user->id;
						$device->update();
					}
				} else if ($deviceToken != $user->deviceToken) {
					$oldOwner = User::findFirstByDeviceToken($deviceToken);
					if ($oldOwner) {
						$oldOwner->assign(['deviceToken' => null])->update();
					}
					$user->assign(['deviceToken' => $deviceToken])->update();
					$user->getDevices()->delete();
				}
			}
			$loginHistory = new LoginHistory;
			$loginHistory->assign(['userId' => $user->id])->create();
			$this->_response['status']               = 1;
			$this->_response['data']['access_token'] = $this->jsonWebToken->encode(['api_key' => $user->apiKey]);
			$this->_response['data']['current_user'] = [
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
				'open_on_sunday'        => $user->openOnSunday,
				'open_on_monday'        => $user->openOnMonday,
				'open_on_tuesday'       => $user->openOnTuesday,
				'open_on_wednesday'     => $user->openOnWednesday,
				'open_on_thursday'      => $user->openOnThursday,
				'open_on_friday'        => $user->openOnFriday,
				'open_on_saturday'      => $user->openOnSaturday,
				'business_opening_hour' => strval($user->businessOpeningHour),
				'business_closing_hour' => strval($user->businessClosingHour),
				'merchant_note'         => $user->merchantNote,
				'minimum_purchase'      => $user->minimumPurchase,
				'delivery_hours'        => array_fill_keys($user->deliveryHours ?: range($user->businessOpeningHour, $user->businessClosingHour), 1),
			];
		} catch (Exception $e) {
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
			WHERE e.user_id = {$this->currentUser->id}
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
			WHERE
				a.id = {$id} AND
				e.user_id = {$this->currentUser->id}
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
			WHERE
				b.id = {$id} AND
				e.user_id = {$this->currentUser->id}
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
			WHERE
				c.id = {$id} AND
				e.user_id = {$this->currentUser->id}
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

	function summaryAction() {
		$businessDays = [
			$this->currentUser->openOnMonday    ? 'Senin'  : ',',
			$this->currentUser->openOnTuesday   ? 'Selasa' : ',',
			$this->currentUser->openOnWednesday ? 'Rabu'   : ',',
			$this->currentUser->openOnThursday  ? 'Kamis'  : ',',
			$this->currentUser->openOnFriday    ? 'Jumat'  : ',',
			$this->currentUser->openOnSaturday  ? 'Sabtu'  : ',',
			$this->currentUser->openOnSunday    ? 'Minggu' : ',',
		];
		$businessHours = range($this->currentUser->businessOpeningHour, $this->currentUser->businessClosingHour);
		if ($hours = $this->currentUser->deliveryHours) {
			foreach ($businessHours as &$hour) {
				if (!in_array($hour, $hours)) {
					$hour = ',';
				} else {
					$hour .= '.00';
				}
			}
		}
		$deliveryHours                               = trim(preg_replace(['/\,+/', '/(0)([1-9])/', '/([1-2]?[0-9]\.00)(-[1-2]?[0-9]\.00)+(-[1-2]?[0-9]\.00)/'], [',', '\1-\2', '\1\3'], implode('', $businessHours)), ',');
		$this->_response['status']                   = 1;
		$this->_response['data']['company']          = $this->currentUser->company;
		$this->_response['data']['address']          = $this->currentUser->address;
		$this->_response['data']['business_days']    = trim(preg_replace(['/\,+/', '/([a-z])([A-Z])/', '/([A-Za-z]+)(-[A-Za-z]+)+(-[A-Za-z]+)/'], [',', '\1-\2', '\1\3'], implode('', $businessDays)), ',') ?: '-';
		$this->_response['data']['business_hours']   = $this->currentUser->businessOpeningHour . '.00 - ' . $this->currentUser->businessClosingHour . '.00 WIB';
		$this->_response['data']['delivery_hours']   = $deliveryHours ? $deliveryHours . ' WIB' : '-';
		$this->_response['data']['minimum_purchase'] = $this->currentUser->minimumPurchase;
		$this->_response['data']['merchant_note']    = $this->currentUser->merchantNote;
		$this->_response['data']['deposit']          = $this->currentUser->deposit;
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}
