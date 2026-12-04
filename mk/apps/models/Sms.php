<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\Callback;
use Phalcon\Filter\Validation\Validator\StringLength;
use SimpleXMLElement;
use stdClass;

#[Source('sms')]
class Sms extends ModelBase {
	public $id;
	public $userId;
	public $body;
	public $createdBy;
	public $createdAt;

	private $_config;

	function onConstruct() {
		$this->_config = $this->getDI()->getConfig()->sms;
	}

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('userId', User::class, 'id', [
			'alias'    => 'user',
			'reusable' => true,
		]);
		$this->hasManyToMany('id', SmsRecipient::class, 'smsId', 'userId', User::class, 'id', ['alias' => 'recipients']);
	}

	function setBody(string $body) {
		$this->body = $body;
	}

	function validation() {
		$validator = new Validation;
		$validator->add('body', new StringLength([
			'min'            => 1,
			'max'            => 140,
			'messageMinimum' => 'pesan harus diisi',
			'messageMaximum' => 'pesan maksimal 140 karakter',
		]));
		$validator->add('recipients', new Callback([
			'callback' => function($data) {
				$ch = curl_init();
				curl_setopt_array($ch, [
					CURLOPT_URL            => sprintf('%s?userkey=%s&passkey=%s', $this->_config->balanceEndpoint, urlencode($this->_config->username), urlencode($this->_config->password)),
					CURLOPT_RETURNTRANSFER => 1,
					CURLOPT_SSL_VERIFYPEER => 0,
				]);
				$response = curl_exec($ch);
				$result = new SimpleXMLElement($response);
				return $result->message->value >= count($data->recipients);
			},
			'message' => 'kredit SMS kurang',
		]));
		return $this->validate($validator);
	}

	function send(array $recipients) {
		if (!$recipients) {
			return false;
		}
		$this->create();
		$master = curl_multi_init();
		$active = null;
		$nodes  = [];
		foreach ($recipients as $recipient) {
			$curl = curl_init();
			$node = new stdClass;
			curl_setopt_array($curl, [
				CURLOPT_URL            => sprintf('%s?userkey=%s&passkey=%s&nohp=%s&pesan=%s', $this->_config->sendEndpoint, urlencode($this->_config->username), urlencode($this->_config->password), $recipient->mobilePhone, urlencode($this->body)),
				CURLOPT_RETURNTRANSFER => 1,
				CURLOPT_SSL_VERIFYPEER => 0,
			]);
			curl_multi_add_handle($master, $curl);
			$node->id   = $recipient->id;
			$node->curl = $curl;
			$nodes[]    = $node;
		}
		do {
			$execution = curl_multi_exec($master, $active);
		} while ($execution == CURLM_CALL_MULTI_PERFORM);
		while ($active && $execution == CURLM_OK) {
			if (curl_multi_select($master) != -1) {
				do {
					$execution = curl_multi_exec($master, $active);
				} while ($execution == CURLM_CALL_MULTI_PERFORM);
			}
		}
		foreach ($nodes as $node) {
			$result       = new SimpleXMLElement(curl_multi_getcontent($node->curl));
			$message      = $result->message;
			$smsRecipient = new SmsRecipient;
			$smsRecipient->assign([
				'smsId'       => $this->id,
				'userId'      => $node->id,
				'mobilePhone' => $message->to,
				'status'      => $message->status == 0 ? 1 : 0,
			])->create();
			curl_multi_remove_handle($master, $node->curl);
		}
		curl_multi_close($master);
		$nodes = null;
		return $this;
	}
}