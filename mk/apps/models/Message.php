<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\PresenceOf;

#[Source('messages')]
class Message extends ModelBase {
	public $id;
	public $subject;
	public $body;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;


	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('createdBy', User::class, 'id', [
			'alias'      => 'sender',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'kategori harus diisi',
			],
		]);
		$this->hasManyToMany('id', MessageRecipient::class, 'messageId', 'userId', User::class, 'id', ['alias' => 'users']);
	}

	function setSubject($subject) {
		$this->subject = $this->sanitize($subject, ['string', 'trim']);
	}

	function setBody($body) {
		$this->body = $this->sanitize($body, ['string', 'trim']);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['subject', 'body'], new PresenceOf([
			'message' => [
				'subject' => 'judul harus diisi',
				'body'    => 'pesan harus diisi',
			],
		]));
		return $this->validate($validator);
	}
}