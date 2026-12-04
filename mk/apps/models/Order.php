<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Application\Models\Enum\OrderStatus;
use DateInterval;
use DatePeriod;
use DateTimeImmutable;
use DateTimeZone;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Callback, Date, InclusionIn, PresenceOf, Regex, Uniqueness};

#[Source('orders')]
class Order extends ModelBase {
	public $id;
	public $code;
	public $name;
	public $email;
	public $address;
	public $villageId;
	public $subdistrictId;
	public $mobilePhone;
	public $finalBill;
	public $status;
	public $merchantId;
	public $buyerId;
	public $adminFee;
	public $originalBill;
	public $shippingCost;
	public $ipAddress;
	public $couponId;
	public $discount;
	public $scheduledDelivery;
	public $actualDelivery;
	public $note;
	public $cancellationReason;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	const array STATUS = [
		OrderStatus::Cancelled->value => 'CANCELLED',
		OrderStatus::Hold->value      => 'HOLD',
		OrderStatus::Completed->value => 'COMPLETED',
	];

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('merchantId', User::class, 'id', [
			'alias'      => 'merchant',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'merchant harus diisi',
			],
		]);
		$this->belongsTo('buyerId', User::class, 'id', [
			'alias'      => 'buyer',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'pembeli harus diisi',
			],
		]);
		$this->belongsTo('couponId', Coupon::class, 'id', [
			'alias'      => 'coupon',
			'reusable'   => true,
			'foreignKey' => ['allowNulls' => true],
		]);
		$this->hasMany('id', OrderProduct::class, 'orderId', [
			'alias' => 'orderProducts',
		]);
		$this->hasManyToMany('id', OrderProduct::class, 'orderId', 'productId', Product::class, 'id', ['alias' => 'products']);
	}

	#[\Override]
	function beforeValidationOnCreate() {
		parent::beforeValidationOnCreate();
		$this->status         = OrderStatus::Hold->value;
		$this->ipAddress      = $this->getDI()->getRequest()->getClientAddress();
		$this->adminFee       = ($this->finalBill >= Setting::findFirstByName('minimum_purchase')->value) ? $this->merchant->adminFee : 0;
		$this->shippingCost ??= 0;
		$this->discount     ??= 0;
		do {
			$this->code = random_int(111111, 999999);
			if (!static::findFirstByCode($this->code)) {
				break;
			}
		} while (1);
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'mobilePhone', 'address', 'villageId', 'subdistrictId', 'scheduledDelivery'], new PresenceOf([
			'message' => [
				'name'              => 'nama harus diisi',
				'mobilePhone'       => 'nomor HP harus diisi',
				'address'           => 'alamat harus diisi',
				'villageId'         => 'kelurahan harus diisi',
				'subdistrictId'     => 'kecamatan harus diisi',
				'scheduledDelivery' => 'waktu pengantaran harus diisi',
			],
		]));
		$validator->add('name', new Regex([
			'pattern' => "/^[A-Za-z'\. ]+$/",
			'message' => 'nama tidak valid',
		]));
		$validator->add('code', new Uniqueness([
			'message' => 'kode order sudah ada',
		]));
		$validator->add('status', new InclusionIn([
			'domain'  => array_keys(static::STATUS),
			'message' => 'status yang valid HOLD, CANCELLED atau COMPLETED',
		]));
		if (!$this->id) {
			$validator->add('scheduledDelivery', new Callback([
				'callback' => function($data) {
					try {
						$scheduledDelivery = DateTimeImmutable::createFromFormat('Y-m-d H:i:s', $data->scheduledDelivery, new DateTimeZone($this->getDI()->getConfig()->timezone));
						$deliveryDay       = $scheduledDelivery->format('l');
					} catch (\Throwable) {
						return false;
					}
					$validDates = [];
					foreach (new DatePeriod($this->getDI()->getCurrentDatetime(), new DateInterval('P1D'), 1) as $date) {
						$validDates[] = $date->format('Y-m-d');
					}
					return in_array($scheduledDelivery->format('Y-m-d'), $validDates) &&
						(($deliveryDay == 'Sunday' && $this->merchant->openOnSunday) ||
						($deliveryDay == 'Monday' && $this->merchant->openOnMonday) ||
						($deliveryDay == 'Tuesday' && $this->merchant->openOnTuesday) ||
						($deliveryDay == 'Wednesday' && $this->merchant->openOnWednesday) ||
						($deliveryDay == 'Thursday' && $this->merchant->openOnThursday) ||
						($deliveryDay == 'Friday' && $this->merchant->openOnFriday) ||
						($deliveryDay == 'Saturday' && $this->merchant->openOnSaturday)) &&
						in_array($scheduledDelivery->format('G'), $this->merchant->deliveryHours) &&
						($scheduledDelivery->format('Y-m-d') === $this->getDI()->getCurrentDatetime()->format('Y-m-d')
						? ($scheduledDelivery->format('G') >= $this->getDI()->getCurrentDatetime()->format('G') + ($this->getDI()->getCurrentDatetime()->format('i') > 29 ? 2 : 1))
						: true);
				},
				'message' => 'tanggal jam pengantaran tidak valid',
			]));
		} else if (OrderStatus::Cancelled->value === $this->status) {
			$validator->add('cancellationReason', new PresenceOf([
				'message' => 'alasan pembatalan harus diisi',
			]));
		}
		if ($this->id && $this->actualDelivery) {
			$validator->add('actualDelivery', new Date([
				'format'  => 'Y-m-d H:i:s',
				'message' => 'jam pengantaran aktual tidak valid',
			]));
		}
		return $this->validate($validator);
	}

	function beforeSave() {
		$this->actualDelivery = $this->actualDelivery ?: null;
		$this->note           = $this->note            ?: null;
	}

	function beforeDelete() {
		foreach ($this->orderProducts as $item) {
			$item->delete();
		}
	}

	function afterCreate() {
		$session = $this->getDI()->getSession();
		$this->buyer->assign([
			'name'      => $this->name,
			'address'   => $this->address,
			'updatedBy' => $session && $session->has('user_id') ? $session->get('user_id') : $this->createdBy,
		])->update();
		$this->_pushNotification('new order', [$this->merchant]);
	}

	function cancel($cancellationReason) {
		$session = $this->getDI()->getSession();
		$this->assign([
			'status'             => OrderStatus::Cancelled->value,
			'cancellationReason' => $cancellationReason ?: null,
			'updatedBy'          => $session && $session->has('user_id') ? $session->get('user_id') : $this->createdBy,
		])->update();
		$this->_pushNotification('cancelled order', [$this->buyer]);
	}

	function complete() {
		$session = $this->getDI()->getSession();
		foreach ($this->getRelated('orderProducts', ['parentId IS NULL']) as $item) {
			if ($item->salePackage) {
				$item->salePackage->assign(['stock' => max(0, $item->salePackage->stock - $item->quantity)])->update();
				continue;
			}
			// stock is kept per merchant, on the merchant's price list entry
			$userProduct = UserProduct::findFirst(['userId = ?0 AND productId = ?1', 'bind' => [$this->merchantId, $item->productId]]);
			$userProduct?->assign(['stock' => max(0, $userProduct->stock - $item->quantity)])->update();
		}
		$this->assign([
			'status'         => OrderStatus::Completed->value,
			'actualDelivery' => $this->getDI()->getCurrentDatetime()->format('Y-m-d H:i:s'),
			'updatedBy'      => $session && $session->has('user_id') ? $session->get('user_id') : $this->createdBy,
		])->update();
		$this->merchant->assign([
			'deposit'   => $this->merchant->deposit - $this->adminFee,
			'updatedBy' => $session && $session->has('user_id') ? $session->get('user_id') : $this->createdBy,
		])->update();
		$this->_pushNotification('delivered order', [$this->buyer]);
	}

	private function _pushNotification($templateName, $recipients) {
		if (!$template = NotificationTemplate::findFirstByName($templateName)) {
			return;
		}
		$notification = new Notification;
		$admins       = User::find([
			'roleId IN ({role_ids:array}) AND status = 1',
			'bind' => ['role_ids' => [Role::SUPER_ADMIN, Role::ADMIN]],
		]);
		foreach ($admins as $admin) {
			$recipients[] = $admin;
		}
		foreach (['title', 'adminTargetUrl', 'merchantTargetUrl', 'oldMobileTargetUrl', 'newMobileTargetUrl'] as $attribute) {
			$notification->$attribute = strtr((string) $template->$attribute, ['{order_id}' => $this->code]);
		}
		$notification->message                   = $notification->title;
		$notification->newMobileTargetParameters = json_encode(['orderId' => $this->id]);
		$notification->createdBy                 = $this->createdBy;
		$notification->push($recipients);
	}
}