<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\PresenceOf;
use Phalcon\Filter\Validation\Validator\Uniqueness;

#[Source('subdistricts')]
class Subdistrict extends ModelBase {
	public $id;
	public $cityId;
	public $name;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('cityId', City::class, 'id', [
			'alias'    => 'city',
			'reusable' => true,
		]);
		$this->hasMany('id', Village::class, 'subdistrictId', [
			'alias'      => 'villages',
			'foreignKey' => [
				'message' => 'kecamatan tidak dapat dihapus karena memiliki kelurahan / desa',
			],
		]);
	}

	function setName($name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function validation() {
		$validator = new Validation;
		$validator->add('name', new PresenceOf([
			'message' => 'nama harus diisi',
		]));
		$validator->add(['cityId', 'name'], new Uniqueness([
			'convert' => function(array $values) : array {
				$values['name'] = strtolower($values['name']);
				return $values;
			},
			'message' => 'nama sudah ada',
		]));
		return $this->validate($validator);
	}
}
