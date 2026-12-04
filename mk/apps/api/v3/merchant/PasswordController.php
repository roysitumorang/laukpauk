<?php

namespace Application\Api\V3\Merchant;

use Application\Models\Device;
use Application\Models\Role;
use Application\Models\User;
use Exception;

class PasswordController extends ControllerBase {
	function saveAction() {
		$deviceToken = $this->post->device_token ?? null;
		try {
			if (!$this->post->old_password) {
				throw new Exception('Password Lama harus diisi.');
			}
			if (!$this->currentUser->verifyPassword($this->post->old_password ?? null)) {
				throw new Exception('Password Lama salah.');
			}
			if (!$this->post->new_password) {
				throw new Exception('Password Baru harus diisi.');
			}
			$this->currentUser->setNewPassword($this->post->new_password);
			$this->currentUser->setNewPasswordConfirmation($this->post->new_password);
			if (!$this->currentUser->validation() || !$this->currentUser->update()) {
				throw new Exception('Ganti password tidak berhasil!');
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
					} else if ($device->userId != $this->currentUser->id) {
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
			$this->_response['status'] = 1;
			throw new Exception('Ganti password berhasil!');
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function sendResetTokenAction() {
		try {
			if (!$this->post->mobile_phone || !($user = User::findFirst(['roleId = ?0 AND mobilePhone = ?1', 'bind' => [Role::MERCHANT, $this->post->mobile_phone]]))) {
				throw new Exception('No HP tidak terdaftar!');
			}
			if ($user->status == -1) {
				throw new Exception('Akun Anda telah dinonaktifkan!');
			}
			$user->sendPasswordResetToken();
			$this->_response['status'] = 1;
			throw new Exception('Token password telah dikirim via sms!');
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function resetAction() {
		$deviceToken = $this->post->device_token ?? null;
		try {
			if (!$this->post->password_reset_token || !($user = User::findFirst(['roleId = ?0 AND passwordResetToken = ?1 AND status = 1', 'bind' => [Role::MERCHANT, $this->post->password_reset_token]]))) {
				throw new Exception('Token reset password tidak valid!.');
			}
			if (!$this->post->new_password) {
				throw new Exception('Password baru harus diisi.');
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
			if (!$user->resetPassword($this->post->new_password)) {
				throw new Exception('Reset password tidak berhasil!');
			}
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
			throw new Exception('Reset password berhasil!');
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}
}