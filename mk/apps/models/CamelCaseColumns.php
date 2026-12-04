<?php

declare(strict_types=1);

namespace Application\Models;

use Phalcon\Support\Helper\Str\Camelize;

/**
 * Column map for models: attributes are the camelCase form of the snake_case
 * table columns (users.mobile_phone <-> $user->mobilePhone). PHQL, relations
 * and validators use the attribute names; raw SQL keeps the column names.
 */
trait CamelCaseColumns {
	function columnMap(): array {
		static $maps = [];
		if (!isset($maps[static::class])) {
			$camelize = new Camelize();
			$columns  = array_map(fn($column) => $column->getName(), $this->getReadConnection()->describeColumns($this->getSource(), $this->getSchema()));
			$maps[static::class] = array_combine($columns, array_map(fn($column) => $camelize($column, '_', true), $columns));
		}
		return $maps[static::class];
	}

	/**
	 * Model::assign() for data keyed by column name, such as form fields.
	 */
	function assignColumns(array $data, ?array $whiteList = null): static {
		return $this->assign($data, $whiteList, $this->getModelsMetaData()->getColumnMap($this));
	}
}
