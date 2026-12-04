<?php

namespace Application\Api\V3\Buyer;

use Application\Library\Auth\BuyerAccessToken;
use Application\Models\{Role, Setting, User};
use IntlDateFormatter;
use Phalcon\Mvc\Controller;

abstract class ControllerBase extends Controller {
	const string INVALID_API_KEY_MESSAGE = 'API key tidak valid, silahkan logout dan login kembali!';
	protected $_response = [
		'status' => -1,
		'data'   => [],
	];
	protected $_currentUser;
	protected $_post;
	protected $_server;
	protected $_dateFormatter;

	function initialize() {
		if (Setting::findFirstByName('maintenance_mode')->value) {
			$this->_response['offline'] = 1;
			$this->response->setJsonContent($this->_response);
			$this->response->send();
			exit;
		}
		$this->_post          = $this->request->getJsonRawBody();
		$this->_server        = json_decode($this->request->getServer('HTTP_USER_DATA') ?? '');
		$this->_dateFormatter = new IntlDateFormatter(
			'id_ID',
			IntlDateFormatter::FULL,
			IntlDateFormatter::NONE,
			$this->currentDatetime->getTimezone(),
			IntlDateFormatter::GREGORIAN,
			'd MMM yyyy'
		);
	}

	function beforeExecuteRoute() {
		try {
			if (!$accessToken = strtr((string) filter_input(INPUT_SERVER, 'Authorization'), ['Bearer ' => ''])) {
				throw new \Exception(static::INVALID_API_KEY_MESSAGE);
			}
			$payload = new BuyerAccessToken($this->config->encryptionKey)->read($accessToken);
			if (!isset($payload->api_key) || !$this->_currentUser = User::findFirst(['status = 1 AND roleId = ?0 AND apiKey = ?1', 'bind' => [Role::BUYER, $payload->api_key]])) {
				throw new \Exception(static::INVALID_API_KEY_MESSAGE);
			}
			$this->_response['version'] = $this->db->fetchColumn("SELECT a.version FROM releases a WHERE a.user_type = 'buyer' AND NOT EXISTS(SELECT 1 FROM releases b WHERE b.user_type = a.user_type AND b.id > a.id)");
		} catch (\Exception $e) {
			$this->_response['invalid_api_key'] = 1;
			$this->_response['message']         = $e->getMessage();
			$this->response->setJsonContent($this->_response);
			$this->response->send();
			exit;
		}
	}
}
