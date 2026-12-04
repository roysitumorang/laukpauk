<?php

namespace Application\Api\V3\Merchant;

use Application\Models\Role;
use Application\Models\Setting;
use Exception;
use Phalcon\Mvc\Controller;

abstract class ControllerBase extends Controller {
	const string INVALID_API_ENDPOINT_MESSAGE = 'API endpoint tidak valid, silahkan instal ulang aplikasi Anda.';
	const string OFFLINE_MESSAGE              = 'Mohon maaf, server sedang dalam maintenance.';
	const string EXPIRED_TOKEN_MESSAGE        = 'Token expired, silahkan logout dan login kembali.';
	protected $_response = [
		'status' => -1,
		'data'   => [],
	];

	function onConstruct() {
		try {
			$currentUser = $this->currentUser;
			if ($currentUser && $currentUser->roleId != Role::MERCHANT) {
				throw new Exception(static::INVALID_API_ENDPOINT_MESSAGE);
			}
			if (Setting::findFirstByName('maintenance_mode')->value) {
				$this->_response['offline'] = 1;
				throw new Exception(static::OFFLINE_MESSAGE);
			}
		} catch (Exception $e) {
			$this->_response['message'] = match ($message = $e->getMessage()) {
				'Expired token'                       => static::EXPIRED_TOKEN_MESSAGE,
				static::INVALID_API_ENDPOINT_MESSAGE,
				static::OFFLINE_MESSAGE               => $message,
				default                               => 'Token tidak valid, silahkan logout dan login kembali.',
			};
			$this->response->setJsonContent($this->_response);
			$this->response->send();
			exit;
		}
		$latestVersion = $this->db->fetchColumn("SELECT a.version FROM releases a WHERE a.user_type = 'merchant' AND NOT EXISTS(SELECT 1 FROM releases b WHERE b.user_type = a.user_type AND b.id > a.id)");
		if ($latestVersion != $this->request->getServer('HTTP_APP_VERSION')) {
			$this->_response['message'] = "Tersedia update versi {$latestVersion}, silahkan download di Play Store dan instal.";
		}
		$gpsCoordinates = json_decode($this->request->getServer('HTTP_GPS_COORDINATES') ?? '', true);
		if ($currentUser && $gpsCoordinates && ($currentUser->latitude != $gpsCoordinates['latitude'] || $currentUser->longitude != $gpsCoordinates['longitude'])) {
			$currentUser->assignColumns($gpsCoordinates)->update();
		}
		$this->_response['data']['total_new_orders']        = $currentUser ? $currentUser->totalNewOrders() : 0;
		$this->_response['data']['total_new_notifications'] = $currentUser ? $currentUser->totalNewNotifications() : 0;
	}
}