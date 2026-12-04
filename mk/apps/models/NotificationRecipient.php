<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Mvc\Model;

#[\AllowDynamicProperties]
#[Source('notification_recipient')]
class NotificationRecipient extends Model {
	use CamelCaseColumns;

	public $notificationId;
	public $userId;
	public $readAt;

	function initialize() {
		$this->belongsTo('notificationId', Notification::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
		$this->belongsTo('userId', User::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
	}

	function read() {
		return $this->assign(['readAt' => $this->getDI()->getCurrentDatetime()->format('Y-m-d H:i:s')])->update();
	}
}