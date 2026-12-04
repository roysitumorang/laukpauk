<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\PresenceOf;
use Phalcon\Filter\Validation\Validator\Uniqueness;

#[Source('devices')]
class Device extends ModelBase {
	public $id;
	public $userId;
	public $token;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('userId', User::class, 'id', [
			'alias'    => 'user',
			'reusable' => true,
		]);
	}

	function validation() {
		$validator = new Validation;
		$validator->add('token', new PresenceOf([
			'message' => 'token harus diisi',
		]));
		$validator->add('token', new Uniqueness([
			'message' => 'token sudah ada',
		]));
		return $this->validate($validator);
	}
}