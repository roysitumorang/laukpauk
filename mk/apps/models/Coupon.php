<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Date, Digit, InclusionIn, PresenceOf};

#[Source('coupons')]
class Coupon extends ModelBase {
	const array DISCOUNT_TYPES = ['%', 'Rp'];
	const array STATUS         = ['Hold', 'Aktif'];
	const array USAGE_TYPES    = [
		'Sekali Pakai',
		'Berkali-kali',
	];

	public $id;
	public $code;
	public $effectiveDate;
	public $expiryDate;
	public $priceDiscount;
	public $discountType;
	public $status;
	public $multipleUse;
	public $minimumPurchase;
	public $releaseId;
	public $maximumUsage;
	public $description;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->hasMany('id', Order::class, 'couponId', ['alias' => 'orders']);
		$this->belongsTo('releaseId', Release::class, 'id', [
			'alias'    => 'release',
			'reusable' => true,
		]);
	}

	function setCode($code) {
		if (!$this->id) {
			$this->code = $code;
		}
	}

	function setDescription($description) {
		$this->description = $description ?: null;
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['code', 'effectiveDate', 'expiryDate', 'priceDiscount', 'discountType', 'status', 'multipleUse', 'minimumPurchase', 'maximumUsage'], new PresenceOf([
			'message' => [
				'code'            => 'kode kupon harus diisi',
				'effectiveDate'   => 'tanggal berlaku harus diisi',
				'expiryDate'      => 'tanggal expired harus diisi',
				'priceDiscount'   => 'diskon harus diisi',
				'discountType'    => 'tipe diskon harus diisi',
				'status'          => 'status harus diisi',
				'multipleUse'     => 'penggunaan harus diisi',
				'minimumPurchase' => 'belanja minimal harus diisi',
				'maximumUsage'    => 'pemakaian maksimal harus diisi',
			],
		]));
		$validator->add(['effectiveDate', 'expiryDate'], new Date([
			'format'  => [
				'effectiveDate' => 'Y-m-d',
				'expiryDate'    => 'Y-m-d',
			],
			'message' => [
				'effectiveDate' => 'tanggal berlaku tidak valid',
				'expiryDate'    => 'tanggal expired tidak valid',
			],
		]));
		$validator->add(['priceDiscount', 'minimumPurchase', 'maximumUsage'], new Digit([
			'message' => [
				'priceDiscount'   => 'diskon tidak valid',
				'minimumPurchase' => 'belanja minimal tidak valid',
				'maximumUsage'    => 'pemakaian maksimal tidak valid',
			],
		]));
		$validator->add(['discountType', 'multipleUse', 'status'], new InclusionIn([
			'domain'  => [
				'discountType' => array_keys(static::DISCOUNT_TYPES),
				'multipleUse'  => array_keys(static::USAGE_TYPES),
				'status'       => array_keys(static::STATUS),
			],
			'message' => [
				'discountType' => 'tipe diskon tidak valid',
				'multipleUse'  => 'penggunaan tidak valid',
				'status'       => 'status tidak valid',
			],
		]));
		return $this->validate($validator);
	}

	function beforeSave() {
		$this->releaseId = $this->releaseId ?: null;
	}
}
