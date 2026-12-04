<?php

declare(strict_types=1);

namespace Application\Library\View;

use Phalcon\Html\Helper\Input\Select;
use Phalcon\Html\Helper\Input\Select\ArrayData;
use Phalcon\Html\TagFactory;

/**
 * "selectField" helper of the tag service: a <select> built with Phalcon's
 * Html\Helper\Input\Select from an array (value => label) or from rows
 * (models, Row objects or arrays) mapped through [valueField, labelField].
 *
 *     {{ tag.selectField('province_id', provinces, province_id, ['class': 'form-control'], ['id', 'name'], '- pilih -') }}
 */
final readonly class SelectField {
	function __construct(private TagFactory $tag) {}

	function __invoke(
		string $name,
		iterable $options,
		mixed $value = null,
		array $attributes = [],
		?array $using = null,
		?string $placeholder = null,
		string $placeholderValue = '',
	): string {
		/** @var Select $select */
		$select = $this->tag->newInstance('inputSelect');
		$select('', PHP_EOL, ['name' => $name] + (str_contains($name, '[') ? [] : ['id' => $name]) + $attributes);
		// selected() persists on the shared helper instance, so always reset it
		$select->selected($value === null ? '' : (string) $value);
		if ($placeholder !== null) {
			$select->addPlaceholder($placeholder, $placeholderValue);
		}
		return (string) $select->fromData(new ArrayData($using ? self::map($options, ...$using) : (is_array($options) ? $options : iterator_to_array($options))));
	}

	private static function map(iterable $rows, string $valueField, string $labelField): array {
		$options = [];
		foreach ($rows as $row) {
			$options[(string) self::field($row, $valueField)] = self::field($row, $labelField);
		}
		return $options;
	}

	private static function field(mixed $row, string $field): mixed {
		return match (true) {
			is_array($row)                       => $row[$field] ?? null,
			method_exists($row, 'readAttribute') => $row->readAttribute($field),
			default                              => $row->{$field} ?? null,
		};
	}
}
