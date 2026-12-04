<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Db\Enum as Db;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Digit, PresenceOf};

#[Source('order_product')]
class OrderProduct extends ModelBase {
	public $id;
	public $parentId;
	public $orderId;
	public $salePackageId;
	public $productId;
	public $name;
	public $price;
	public $stockUnit;
	public $quantity;
	public $createdBy;
	public $createdAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('orderId', Order::class, 'id', [
			'alias'      => 'order',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'order tidak ditemukan',
			],
		]);
		$this->belongsTo('parentId', OrderProduct::class, 'id', [
			'alias'    => 'parent',
			'reusable' => true,
		]);
		$this->hasMany('id', OrderProduct::class, 'parentId', [
			'alias' => 'children',
		]);
		$this->belongsTo('salePackageId', SalePackage::class, 'id', [
			'alias'    => 'salePackage',
			'reusable' => true,
		]);
		$this->belongsTo('productId', Product::class, 'id', [
			'alias'    => 'product',
			'reusable' => true,
		]);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'price', 'stockUnit', 'quantity'], new PresenceOf([
			'message' => [
				'name'      => 'nama produk harus diisi',
				'price'     => 'harga satuan harus diisi',
				'stockUnit' => 'satuan harus diisi',
				'quantity'  => 'jumlah harus diisi',
			],
		]));
		$validator->add(['price', 'quantity'], new Digit([
			'message' => [
				'price'    => 'harga satuan harus dalam angka',
				'quantity' => 'jumlah harus dalam angka',
			],
		]));
		return $this->validate($validator);
	}

	function afterCreate() {
		if (!$this->salePackageId) {
			return;
		}
		$result = $this->getDI()->getDb()->query(<<<QUERY
			SELECT
				c.id,
				c.name,
				c.stock_unit,
				b.price,
				b.published,
				a.quantity
			FROM
				sale_package_product a
				JOIN user_product b ON a.user_product_id = b.id
				JOIN products c ON b.product_id = c.id
			WHERE
				a.sale_package_id = {$this->salePackageId}
QUERY
		);
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($item = $result->fetch()) {
			$orderProduct = new static;
			$orderProduct->assign([
				'parentId'      => $this->id,
				'orderId'       => $this->orderId,
				'salePackageId' => null,
				'productId'     => $item->id,
				'name'          => $item->name,
				'price'         => $item->price,
				'stockUnit'     => $item->stock_unit,
				'quantity'      => $item->quantity * $this->quantity,
				'createdBy'     => $this->createdBy,
				'createdAt'     => $this->createdAt,
			])->create();
		}
	}
}