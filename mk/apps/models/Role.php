<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
#[Source('roles')]
class Role extends ModelBase {
	const int ANONYMOUS   = 0;
	const int SUPER_ADMIN = 1;
	const int ADMIN       = 2;
	const int MERCHANT    = 3;
	const int BUYER       = 4;

	public $id;
	public $name;
	public $description;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->hasMany('id', User::class, 'roleId', ['alias' => 'users']);
	}
}