<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\StringLength;

#[Source('notifications')]
class Notification extends ModelBase {
	public $id;
	public $userId;
	public $title;
	public $message;
	public $adminTargetUrl;
	public $merchantTargetUrl;
	public $oldMobileTargetUrl;
	public $newMobileTargetUrl;
	public $newMobileTargetParameters;
	public $createdBy;
	public $createdAt;


	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('userId', User::class, 'id', [
			'alias'    => 'user',
			'reusable' => true,
		]);
		$this->hasManyToMany('id', NotificationRecipient::class, 'notificationId', 'userId', User::class, 'id', ['alias' => 'recipients']);
	}

	function setTitle($title) {
		$this->title = $this->sanitize($title, ['string', 'trim']);
	}

	function setMessage($message) {
		$this->message = $this->sanitize($message, 'trim');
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

	function setNewMobileTargetParameters($newMobileTargetParameters) {
		$this->newMobileTargetParameters = $newMobileTargetParameters;
	}

	#[\Override]
	function beforeValidationOnCreate() {
		parent::beforeValidationOnCreate();
		if (!$this->newMobileTargetUrl) {
			$this->newMobileTargetUrl = 'tab.notification';
		}
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['title', 'message', 'adminTargetUrl', 'merchantTargetUrl', 'oldMobileTargetUrl', 'newMobileTargetUrl'], new StringLength([
			'min' => [
				'title'              => 1,
				'message'            => 1,
				'adminTargetUrl'     => 1,
				'merchantTargetUrl'  => 1,
				'oldMobileTargetUrl' => 1,
				'newMobileTargetUrl' => 1,
			],
			'max' => [
				'title'              => 200,
				'message'            => 1024,
				'adminTargetUrl'     => 200,
				'merchantTargetUrl'  => 200,
				'oldMobileTargetUrl' => 200,
				'newMobileTargetUrl' => 200,
			],
			'messageMinimum' => [
				'title'              => 'judul harus diisi',
				'message'            => 'pesan harus diisi',
				'adminTargetUrl'     => 'link target admin harus diisi',
				'merchantTargetUrl'  => 'link target merchant harus diisi',
				'oldMobileTargetUrl' => 'link target mobile lama harus diisi',
				'newMobileTargetUrl' => 'link target mobile baru harus diisi',
			],
			'messageMaximum' => [
				'title'              => 'judul maksimal 200 karakter',
				'message'            => 'pesan maksimal 1024 karakter',
				'adminTargetUrl'     => 'link target admin maksimal 200 karakter',
				'merchantTargetUrl'  => 'link target merchant maksimal 200 karakter',
				'oldMobileTargetUrl' => 'link target mobile lama maksimal 200 karakter',
				'newMobileTargetUrl' => 'link target mobile baru maksimal 200 karakter',
			]
		]));
		return $this->validate($validator);
	}

	function push(array $recipients) {
		if (!$this->validation() || !$this->create()) {
			return false;
		}
		if (!$this->newMobileTargetParameters) {
			$this->assign(['newMobileTargetParameters' => sprintf('{"notificationId":%d}', $this->id)])->update();
		}
		$onesignalDeviceTokens = [];
		$fcmDeviceTokens       = [];
		foreach ($recipients as $recipient) {
			$deviceTokenExists = false;
			if ($recipient->deviceToken) {
				$fcmDeviceTokens[] = $recipient->deviceToken;
				$deviceTokenExists = true;
			} else {
				foreach ($recipient->devices as $device) {
					$onesignalDeviceTokens[] = $device->token;
					$deviceTokenExists       = true;
				}
			}
			if ($deviceTokenExists || ($recipient->status == 1 && ($recipient->roleId == Role::SUPER_ADMIN || $recipient->roleId == Role::ADMIN))) {
				$relation = new NotificationRecipient([
					'notificationId' => $this->id,
					'userId'         => $recipient->id,
				]);
				$relation->create();
			}
		}
		if ($onesignalDeviceTokens) {
			$config = $this->getDI()->getConfig()->onesignal;
			$ch     = curl_init();
			curl_setopt_array($ch, [
				CURLOPT_URL        => 'https://onesignal.com/api/v1/notifications',
				CURLOPT_POST       => 1,
				CURLOPT_HTTPHEADER => [
					'Content-Type: application/json; charset=utf-8',
					'Authorization: Basic ' . $config->apiKey,
				],
				CURLOPT_RETURNTRANSFER => 1,
				CURLOPT_SSL_VERIFYPEER => 0,
				CURLOPT_POSTFIELDS     => json_encode([
					'app_id'             => $config->appId,
					'include_player_ids' => $onesignalDeviceTokens,
					'priority'           => 10,
					'headings'           => ['en' => $this->title],
					'contents'           => ['en' => $this->message],
					'data'               => [
						'link'              => $this->oldMobileTargetUrl,
						'target_url'        => $this->newMobileTargetUrl,
						'target_parameters' => json_decode($this->newMobileTargetParameters),
					],
				]),
			]);
			curl_exec($ch);
		}
		if ($fcmDeviceTokens) {
			$ch = curl_init('https://fcm.googleapis.com/fcm/send');
			curl_setopt_array($ch, [
				CURLOPT_POST       => 1,
				CURLOPT_HTTPHEADER => [
					'Authorization: key=' . $this->getDI()->getConfig()->pushApiKey,
					'Content-Type: application/json',
				],
				CURLOPT_RETURNTRANSFER => 1,
				CURLOPT_SSL_VERIFYPEER => 0,
				CURLOPT_POSTFIELDS     => json_encode([
					'registration_ids' => $fcmDeviceTokens,
					'priority'         => 'high',
					'notification'     => [
						'title'        => $this->title,
						'body'         => $this->message,
						'sound'        => 'default',
						'click_action' => 'FCM_PLUGIN_ACTIVITY',
						'icon'         => 'fcm_push_icon'
					],
					'data'             => [
						'target_url'        => $this->newMobileTargetUrl,
						'target_parameters' => json_decode($this->newMobileTargetParameters),
					],
				]),
			]);
			curl_exec($ch);
		}
		return true;
	}
}