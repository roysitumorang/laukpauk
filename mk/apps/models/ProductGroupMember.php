<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
#[Source('product_group_member')]
class ProductGroupMember extends ModelBase {
	public $productGroupId;
	public $productId;
	public $createdBy;
	public $createdAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('productGroupId', ProductGroup::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
		$this->belongsTo('productId', Product::class, 'id', [
			'foreignKey' => ['allowNulls' => false],
		]);
	}
}