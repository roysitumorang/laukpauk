<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{InclusionIn, PresenceOf, Uniqueness};

#[Source('cities')]
class City extends ModelBase {
	const array TYPES = ['Kabupaten', 'Kota'];

	public $id;
	public $provinceId;
	public $type;
	public $name;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('provinceId', Province::class, 'id', [
			'alias'    => 'province',
			'reusable' => true,
		]);
		$this->hasMany('id', Subdistrict::class, 'cityId', [
			'alias'      => 'subdistricts',
			'foreignKey' => [
				'message' => 'kota / kabupaten tidak dapat dihapus karena memiliki kecamatan',
			],
		]);
	}


	function setType($type) {
		$this->type = $this->sanitize($type, ['string', 'trim']);
	}

	function setName($name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'type'], new PresenceOf([
			'message' => [
				'name' => 'nama harus diisi',
				'type' => 'tipe harus diisi',
			],
		]));
		$validator->add('type', new InclusionIn([
			'message' => 'tipe yang valid ' . implode(' atau ', static::TYPES),
			'domain'  => static::TYPES,
		]));
		$validator->add(['provinceId', 'name', 'type'], new Uniqueness([
			'convert' => function(array $values) : array {
				$values['name'] = strtolower($values['name']);
				return $values;
			},
			'message' => 'kabupaten / kota sudah ada',
		]));
		return $this->validate($validator);
	}
}