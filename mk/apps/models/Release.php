<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\InclusionIn;
use Phalcon\Filter\Validation\Validator\PresenceOf;
use Phalcon\Filter\Validation\Validator\Uniqueness;

#[Source('releases')]
class Release extends ModelBase {
	const array USER_TYPES = ['buyer', 'merchant'];

	public $id;
	public $userType;
	public $version;
	public $features;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->keepSnapshots(true);
		$this->hasMany('id', Coupon::class, 'releaseId', ['alias' => 'releases']);
	}

	function setUserType($userType) {
		$this->userType = $userType;
	}

	function setVersion($version) {
		$this->version = $version;
	}

	function setFeatures($features) {
		$this->features = $features;
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['userType', 'version', 'features'], new PresenceOf([
			'message' => [
				'userType' => 'tipe user harus diisi',
				'version'  => 'versi harus diisi',
				'features' => 'fitur harus diisi',
			],
		]));
		$validator->add(['userType', 'version'], new Uniqueness([
			'convert' => function(array $values) : array {
				$values['version'] = strtolower($values['version']);
				return $values;
			},
			'message' => 'tipe user dan versi sudah ada',
		]));
		$validator->add('userType', new InclusionIn([
			'domain'  => static::USER_TYPES,
			'message' => 'tipe user antara buyer dan merchant',
		]));
		return $this->validate($validator);
	}
}