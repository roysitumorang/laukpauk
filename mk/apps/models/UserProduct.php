<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Digit, InclusionIn, PresenceOf, Uniqueness};

#[Source('user_product')]
class UserProduct extends ModelBase {
	public $id;
	public $userId;
	public $productId;
	public $price;
	public $stock;
	public $published;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	function onConstruct() {
		$this->_uploadConfig = $this->getDI()->getConfig()->upload;
	}

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->keepSnapshots(true);
		$this->belongsTo('userId', User::class, 'id', [
			'alias'      => 'user',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'merchant harus diisi',
			],
		]);
		$this->belongsTo('productId', Product::class, 'id', [
			'alias'      => 'product',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'produk harus diisi',
			],
		]);
		$this->hasManyToMany('id', SalePackageProduct::class, 'userProductId', 'salePackageId', SalePackage::class, 'id', ['alias' => 'salePackages']);
	}

	function setPrice($price) {
		$this->price = $this->sanitize($price, 'int') ?: 0;
	}

	function setStock($stock) {
		$this->stock = $this->sanitize($stock, 'int') ?: 0;
	}

	function setPublished($published) {
		$this->published = $this->sanitize($published, 'int');
	}

	function beforeValidation() {
		$this->published ??= 0;
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['price', 'stock'], new PresenceOf([
			'message' => [
				'price' => 'harga harus diisi',
				'stock' => 'stok harus diisi',
			],
		]));
		$validator->add(['userId', 'productId'], new Uniqueness([
			'message' => 'produk sudah ada',
		]));
		$validator->add(['price', 'stock'], new Digit([
			'message' => [
				'price' => 'harga harus dalam bentuk angka',
				'stock' => 'stok harus dalam bentuk angka',
			],
		]));
		$validator->add('published', new InclusionIn([
			'message' => 'tampilkan antara 0 atau 1',
			'domain'  => [0, 1],
		]));
		return $this->validate($validator);
	}

	function beforeSave() {
		if (!$this->price) {
			$this->published = 0;
		}
	}
}