<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\PresenceOf;
use Phalcon\Filter\Validation\Validator\Uniqueness;

#[Source('settings')]
class Setting extends ModelBase {
	public $id;
	public $name;
	public $value;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;



	function setName(string $name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function setValue(string $value) {
		$this->value = $this->sanitize($value, ['string', 'trim']);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'value'], new PresenceOf([
			'message' => [
				'name'  => 'nama harus diisi',
				'value' => 'nilai harus diisi',
			]
		]));
		$validator->add('name', new Uniqueness([
			'convert' => function(array $values) : array {
				$values['name'] = strtolower($values['name']);
				return $values;
			},
			'message' => 'nama sudah ada',
		]));
		return $this->validate($validator);
	}
}
