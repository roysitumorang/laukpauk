<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
#[Source('sms_recipient')]
class SmsRecipient extends ModelBase {
	public $smsId;
	public $userId;
	public $mobilePhone;
	public $status;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('smsId', Sms::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
		$this->belongsTo('userId', User::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
	}
}