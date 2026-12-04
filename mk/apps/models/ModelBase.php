<?php

namespace Application\Models;

use Phalcon\Mvc\Model;

/**
 * Phalcon hydrates every table column onto the model and the application attaches
 * ad-hoc attributes (rank, thumbnail, ...); PHP 8.2+ requires opting in to that.
 */
#[\AllowDynamicProperties]
class ModelBase extends Model {
	use CamelCaseColumns;

	protected $_uploadConfig;

	/**
	 * Applies Phalcon 5 sanitizers to setter input. A missing value (null) is
	 * sanitized as an empty string, as the setters always stored it.
	 */
	protected function sanitize(mixed $value, string|array $sanitizers): mixed {
		return $this->getDI()->getShared('filter')->sanitize($value ?? '', $sanitizers);
	}

	function initialize() {
		if (property_exists($this, 'updatedBy') && property_exists($this, 'updatedAt')) {
			$this->skipAttributesOnCreate([
				'updatedBy',
				'updatedAt',
			]);
		}
		if (property_exists($this, 'createdBy') && property_exists($this, 'createdAt')) {
			$this->skipAttributesOnUpdate([
				'createdBy',
				'createdAt',
			]);
		}
	}

	function beforeValidationOnCreate() {
		if (property_exists($this, 'createdBy') && property_exists($this, 'createdAt')) {
			$session         = $this->getDI()->getSession();
			$this->createdBy = $this->createdBy ?: ($session && $session->has('user_id') ? $session->get('user_id') : null);
			$this->createdAt = $this->getDI()->getCurrentDatetime()->format('Y-m-d H:i:s.u');
		}
	}

	function beforeValidationOnUpdate() {
		if (property_exists($this, 'updatedBy') && property_exists($this, 'updatedAt')) {
			$session         = $this->getDI()->getSession();
			$this->updatedBy = $this->updatedBy ?: ($session && $session->has('user_id') ? $session->get('user_id') : null);
			$this->updatedAt = $this->getDI()->getCurrentDatetime()->format('Y-m-d H:i:s.u');
		}
	}
}