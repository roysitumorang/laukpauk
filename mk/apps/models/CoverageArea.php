<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Callback, PresenceOf, Uniqueness};

#[Source('coverage_area')]
class CoverageArea extends ModelBase {
	public $id;
	public $userId;
	public $villageId;
	public $shippingCost;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('userId', User::class, 'id', [
			'alias'      => 'user',
			'foreignKey' => ['allowNulls' => false],
		]);
		$this->belongsTo('villageId', Village::class, 'id', [
			'alias'      => 'village',
			'foreignKey' => ['allowNulls' => false],
		]);
	}

	function setShippingCost($shippingCost) {
		$this->shippingCost = $this->sanitize($shippingCost, 'int');
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['userId', 'villageId'], new PresenceOf([
			'message' => [
				'userId'    => 'penjual harus diisi',
				'villageId' => 'kelurahan harus diisi',
			]
		]));
		$validator->add(['userId', 'villageId'], new Uniqueness([
			'message' => 'kelurahan sudah ada',
		]));
		$validator->add('shippingCost', new Callback([
			'callback' => fn($data) => filter_var($data->shippingCost, FILTER_VALIDATE_INT) !== false && $data->shippingCost >= 0,
			'message'  => 'ongkos kirim harus diisi angka, minimal 0',
		]));
		return $this->validate($validator);
	}
}