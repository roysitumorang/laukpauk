<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\PresenceOf;

#[Source('feedbacks')]
class Feedback extends ModelBase {
	public $id;
	public $content;
	public $createdBy;
	public $createdAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('createdBy', User::class, 'id', [
			'alias'    => 'user',
			'reusable' => true,
		]);
	}

	function validation() {
		$validator = new Validation;
		$validator->add('content', new PresenceOf([
			'message' => 'feedback harus diisi',
		]));
		return $this->validate($validator);
	}
}
