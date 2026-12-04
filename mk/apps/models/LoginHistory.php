<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Mvc\Model;

#[\AllowDynamicProperties]
#[Source('login_history')]
class LoginHistory extends Model {
	use CamelCaseColumns;

	public $id;
	public $userId;
	public $signInAt;
	public $ipAddress;
	public $userAgent;

	function initialize() {
		$this->belongsTo('userId', User::class, 'id', [
			'alias'    => 'user',
			'reusable' => true,
		]);
	}

	function beforeValidationOnCreate() {
		$di = $this->getDI();
		$this->signInAt = $di->getCurrentDatetime()->format('Y-m-d H:i:s');
		$this->ipAddress = $di->getRequest()->getClientAddress();
		$this->userAgent = $di->getRequest()->getUserAgent();
	}
}