<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\PresenceOf;
use Phalcon\Filter\Validation\Validator\Uniqueness;

#[Source('notification_templates')]
class NotificationTemplate extends ModelBase {
	public $id;
	public $name;
	public $title;
	public $adminTargetUrl;
	public $merchantTargetUrl;
	public $oldMobileTargetUrl;
	public $newMobileTargetUrl;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;



	function setName($name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function setTitle($title) {
		$this->title = $this->sanitize($title, ['string', 'trim']);
	}

	function setAdminTargetUrl($adminTargetUrl) {
		$this->adminTargetUrl = $this->sanitize($adminTargetUrl, ['string', 'trim']);
	}

	function setMerchantTargetUrl($merchantTargetUrl) {
		$this->merchantTargetUrl = $this->sanitize($merchantTargetUrl, ['string', 'trim']);
	}

	function setOldMobileTargetUrl($oldMobileTargetUrl) {
		$this->oldMobileTargetUrl = $this->sanitize($oldMobileTargetUrl, ['string', 'trim']);
	}

	function setNewMobileTargetUrl($newMobileTargetUrl) {
		$this->newMobileTargetUrl = $this->sanitize($newMobileTargetUrl, ['string', 'trim']);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'title', 'adminTargetUrl', 'merchantTargetUrl', 'oldMobileTargetUrl', 'newMobileTargetUrl'], new PresenceOf([
			'message' => [
				'name'               => 'nama harus diisi',
				'title'              => 'teks harus diisi',
				'adminTargetUrl'     => 'link admin harus diisi',
				'merchantTargetUrl'  => 'link merchant harus diisi',
				'oldMobileTargetUrl' => 'link mobile lama harus diisi',
				'newMobileTargetUrl' => 'link mobile baru harus diisi',
			],
		]));
		$validator->add('name', new Uniqueness([
			'message' => 'nama sudah ada',
		]));
		return $this->validate($validator);
	}
}