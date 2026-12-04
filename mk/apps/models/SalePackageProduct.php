<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Digit, Uniqueness};

#[Source('sale_package_product')]
class SalePackageProduct extends ModelBase {
	public $id;
	public $salePackageId;
	public $userProductId;
	public $quantity;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->keepSnapshots(true);
		$this->belongsTo('salePackageId', SalePackage::class, 'id', [
			'alias'      => 'salePackage',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'paket penjualan harus diisi',
			],
		]);
		$this->belongsTo('userProductId', UserProduct::class, 'id', [
			'alias'      => 'userProduct',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'produk harus diisi',
			],
		]);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['salePackageId', 'userProductId'], new Uniqueness([
			'message' => 'produk sudah ada dalam paket',
		]));
		$validator->add('quantity', new Digit([
			'message' => 'quantity harus diisi dalam bentuk angka',
		]));
		return $this->validate($validator);
	}
}