<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
#[Source('message_recipients')]
class MessageRecipient extends ModelBase {
	public $id;
	public $messageId;
	public $userId;
	public $readAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('messageId', Message::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
		$this->belongsTo('userId', User::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
	}
}