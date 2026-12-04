<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Between, PresenceOf, Uniqueness, Url};

#[Source('product_groups')]
class ProductGroup extends ModelBase {
	public $id;
	public $name;
	public $keywords;
	public $url;
	public $published;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->hasManyToMany('id', ProductGroupMember::class, 'productGroupId', 'productId', Product::class, 'id', ['alias' => 'products']);
	}

	function setName(string $name) {
		$this->name = $name;
	}

	function setPublished(string $published) {
		$this->published = $published;
	}

	function validation() {
		$validator = new Validation;
		$validator->add('name', new PresenceOf([
			'message' => 'nama harus diisi',
		]));
		$validator->add('name', new Uniqueness([
			'message' => 'nama sudah ada',
		]));
		if ($this->url) {
			$validator->add('url', new Url([
				'message' => 'link tidak valid',
			]));
			$validator->add('url', new Uniqueness([
				'message' => 'link sudah ada',
			]));
		}
		$validator->add('published', new Between([
			'minimum' => 0,
			'maximum' => 1,
			'message' => 'tampilkan harus antara 0 and 1',
		]));
		return $this->validate($validator);
	}

	function beforeSave() {
		$this->name     = implode(' ', preg_split('/\s/', $this->name, -1, PREG_SPLIT_NO_EMPTY));
		$this->keywords = $this->getDI()->getDb()->fetchColumn("SELECT TO_TSVECTOR('simple', '{$this->name}')");
		$this->url      = $this->url ?: null;
	}
}