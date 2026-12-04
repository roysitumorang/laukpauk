<?php

namespace Application\Api\V3\Buyer;

use Application\Library\Auth\BuyerAccessToken;
use Application\Models\{Device, Role, User};

class PasswordController extends ControllerBase {
	#[\Override]
	function beforeExecuteRoute() {
		if ($this->dispatcher->getActionName() === 'save') {
			parent::beforeExecuteRoute();
		}
	}

	function saveAction() {
		$deviceToken = $this->_post->device_token ?? null;
		try {
			if (!$this->_post->old_password) {
				throw new \Exception('Password Lama harus diisi.');
			}
			if (!$this->_currentUser->verifyPassword($this->_post->old_password ?? null)) {
				throw new \Exception('Password Lama salah.');
			}
			if (!$this->_post->new_password) {
				throw new \Exception('Password Baru harus diisi.');
			}
			$this->_currentUser->setNewPassword($this->_post->new_password);
			$this->_currentUser->setNewPasswordConfirmation($this->_post->new_password);
			if ($this->_currentUser->validation() && $this->_currentUser->update()) {
				if ($deviceToken) {
					if (strlen($deviceToken) === 36 && !$this->_currentUser->deviceToken) {
						$device = Device::findFirstByToken($deviceToken);
						if (!$device) {
							$device            = new Device;
							$device->userId    = $this->_currentUser->id;
							$device->token     = $deviceToken;
							$device->createdBy = $this->_currentUser->id;
							$device->create();
						} else if ($device->userId != $this->_currentUser->id) {
							$device->userId    = $this->_currentUser->id;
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
				$this->_response['status'] = 1;
				throw new \Exception('Ganti password berhasil!');
			}
			throw new \Exception('Ganti password tidak berhasil!');
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function sendResetTokenAction() {
		try {
			if (!$this->_post->mobile_phone || !($user = User::findFirst(['roleId = ?0 AND mobilePhone = ?1', 'bind' => [Role::BUYER, $this->_post->mobile_phone]]))) {
				throw new \Exception('No HP tidak terdaftar!');
			}
			if ($user->status == -1) {
				throw new \Exception('Akun Anda telah dinonaktifkan!');
			}
			$user->sendPasswordResetToken();
			$this->_response['status'] = 1;
			throw new \Exception('Token password telah dikirim via sms!');
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}

	function resetAction() {
		$deviceToken = $this->_post->device_token ?? null;
		try {
			if (!$this->_post->password_reset_token || !($user = User::findFirst(['status = 1 AND roleId = ?0 AND passwordResetToken = ?1', 'bind' => [Role::BUYER, $this->_post->password_reset_token]]))) {
				throw new \Exception('Token reset password tidak valid!.');
			}
			if (!$this->_post->new_password) {
				throw new \Exception('Password baru harus diisi.');
			}
			if ($user->resetPassword($this->_post->new_password)) {
				if ($deviceToken) {
					if (strlen($deviceToken) === 36 && !$user->deviceToken) {
						$device = Device::findFirstByToken($deviceToken);
						if (!$device) {
							$device            = new Device;
							$device->userId    = $user->id;
							$device->token     = $deviceToken;
							$device->createdBy = $user->id;
							$device->create();
						} else if ($device->userId != $user->id) {
							$device->userId    = $user->id;
							$device->updatedBy = $user->id;
							$device->update();
						}
					} else if ($deviceToken != $user->deviceToken) {
						$oldOwner = User::findFirst(['id != ?0 AND deviceToken = ?1', 'bind' => [$this->_currentUser->id, $deviceToken]]);
						if ($oldOwner) {
							$oldOwner->assign(['deviceToken' => null])->update();
						}
						$user->assign(['deviceToken' => $deviceToken])->update();
						$user->getDevices()->delete();
					}
				}
				$currentUser = [
					'id'           => $user->id,
					'name'         => $user->name,
					'role'         => $user->role->name,
					'mobile_phone' => $user->mobilePhone,
					'address'      => $user->address,
					'subdistrict'  => [
						'id'   => $user->village->subdistrict->id,
						'name' => $user->village->subdistrict->name,
					],
					'village'      => [
						'id'   => $user->village->id,
						'name' => $user->village->name,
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
				throw new \Exception('Reset password berhasil!');
			}
			throw new \Exception('Reset password tidak berhasil!');
		} catch (\Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}
}