<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Application\Library\Security\LegacyPassword;
use Application\Models\Enum\UserStatus;
use Imagick;
use Phalcon\Http\Request\File;
use Phalcon\Encryption\Security\Random;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Callback, Between, Confirmation, Date, Email, Numericality, PresenceOf, Regex, Uniqueness};

#[Source('users')]
class User extends ModelBase {
	const array STATUS = [
		UserStatus::Hold->value      => 'HOLD',
		UserStatus::Active->value    => 'ACTIVE',
		UserStatus::Suspended->value => 'SUSPENDED',
	];
	const array GENDERS        = ['Pria', 'Wanita'];
	const array BUSINESS_HOURS = [
		'opening' => 6,
		'closing' => 22,
	];

	public $id;
	public $roleId;
	public $apiKey;
	public $merchantNote;
	public $minimumPurchase;
	public $adminFee;
	public $accumulationDivisor;
	public $name;
	public $email;
	public $password;
	public $newPassword;
	public $newPasswordConfirmation;
	public $changePassword;
	public $address;
	public $villageId;
	public $subdistrictId;
	public $mobilePhone;
	public $deviceToken;
	public $status;
	public $activatedAt;
	public $activationToken;
	public $passwordResetToken;
	public $deposit;
	public $company;
	public $registrationIp;
	public $gender;
	public $dateOfBirth;
	public $avatar;
	public $newAvatar;
	public $thumbnails;
	public $openOnSunday;
	public $openOnMonday;
	public $openOnTuesday;
	public $openOnWednesday;
	public $openOnThursday;
	public $openOnFriday;
	public $openOnSaturday;
	public $businessOpeningHour;
	public $businessClosingHour;
	public $deliveryHours;
	public $latitude;
	public $longitude;
	public $deliveryMaxDistance;
	public $deliveryFreeDistance;
	public $deliveryRate;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	function onConstruct() {
		$this->_uploadConfig = $this->getDI()->getConfig()->upload;
	}

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->keepSnapshots(true);
		$this->belongsTo('roleId', Role::class, 'id', [
			'alias'      => 'role',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'role harus diisi',
			],
		]);
		$this->belongsTo('villageId', Village::class, 'id', [
			'alias'      => 'village',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'kelurahan harus diisi',
			],
		]);
		$this->belongsTo('subdistrictId', Subdistrict::class, 'id', [
			'alias'      => 'subdistrict',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'kecamatan harus diisi',
			],
		]);
		$this->hasMany('id', LoginHistory::class, 'userId', ['alias' => 'loginHistory']);
		$this->hasMany('id', Order::class, 'buyerId', ['alias' => 'buyerOrders']);
		$this->hasMany('id', Order::class, 'merchantId', ['alias' => 'merchantOrders']);
		$this->hasManyToMany('id', UserProduct::class, 'userId', 'productId', Product::class, 'id', ['alias' => 'products']);
		$this->hasManyToMany('id', CoverageArea::class, 'userId', 'villageId', Village::class, 'id', ['alias' => 'coverageAreas']);
		$this->hasManyToMany('id', MessageRecipient::class, 'userId', 'messageId', Message::class, 'id', ['alias' => 'messages']);
		$this->hasManyToMany('id', NotificationRecipient::class, 'userId', 'notificationId', Notification::class, 'id', ['alias' => 'notifications']);
		$this->hasMany('id', Device::class, 'userId', ['alias' => 'devices']);
		$this->hasManyToMany('id', SmsRecipient::class, 'userId', 'smsId', Sms::class, 'id', ['alias' => 'sms']);
		$this->hasMany('id', Notification::class, 'userId', ['alias' => 'ownNotifications']);
		$this->hasMany('id', Sms::class, 'userId', ['alias' => 'ownSms']);
		$this->hasMany('id', Payment::class, 'userId', ['alias' => 'payments']);
		$this->hasMany('id', SalePackage::class, 'userId', ['alias' => 'salePackages']);
	}

	function setMerchantNote($merchantNote) {
		$this->merchantNote = $this->sanitize($merchantNote, 'trim') ?: null;
	}

	function setMinimumPurchase($minimumPurchase) {
		$this->minimumPurchase = filter_var($minimumPurchase, FILTER_VALIDATE_INT) ?: 0;
	}

	function setAdminFee($adminFee) {
		$this->adminFee = filter_var($adminFee, FILTER_VALIDATE_INT) ?: 0;
	}

	function setAccumulationDivisor($accumulationDivisor) {
		$this->accumulationDivisor = filter_var($accumulationDivisor, FILTER_VALIDATE_INT) ?: 0;
	}

	function setName($name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function setEmail($email) {
		if ($email) {
			$this->email = $this->sanitize($email, ['string', 'trim']);
		}
	}

	/**
	 * Passwords are hashed exactly as typed; they are never sanitized.
	 */
	function setNewPassword(#[\SensitiveParameter] $newPassword) {
		if (is_string($newPassword) && $newPassword !== '') {
			$this->newPassword = $newPassword;
		}
	}

	function setNewPasswordConfirmation(#[\SensitiveParameter] $newPasswordConfirmation) {
		if (is_string($newPasswordConfirmation) && $newPasswordConfirmation !== '') {
			$this->newPasswordConfirmation = $newPasswordConfirmation;
		}
	}

	/**
	 * Checks a login password. A hash created before passwords stopped being
	 * sanitized is matched against the old form once and then replaced by a
	 * hash of the password as typed.
	 */
	function verifyPassword(#[\SensitiveParameter] mixed $password): bool {
		if (!is_string($password) || $password === '' || !$this->password) {
			return false;
		}
		$security = $this->getDI()->getShared('security');
		if ($security->checkHash($password, $this->password)) {
			return true;
		}
		$legacy = LegacyPassword::variant($password);
		if ($legacy === $password || !$security->checkHash($legacy, $this->password)) {
			return false;
		}
		$this->password = $security->hash($password);
		$this->getWriteConnection()->updateAsDict($this->getSource(), ['password' => $this->password], [
			'conditions' => 'id = ?',
			'bind'       => [$this->id],
		]);
		return true;
	}

	function setChangePassword(bool $changePassword = false) {
		$this->changePassword = $changePassword;
	}

	function setAddress($address) {
		if ($address) {
			$this->address = $this->sanitize($address, ['string', 'trim']);
		}
	}

	function setMobilePhone($mobilePhone) {
		// digits, '+' and '-' only; a cast to int would drop the leading zero
		$this->mobilePhone = $this->sanitize($mobilePhone, ['regex' => ['/[^0-9+-]/', '']]);
	}

	function setDeviceToken($deviceToken) {
		$this->deviceToken = $deviceToken;
	}

	function setStatus($status) {
		$this->status = $this->sanitize($status, 'int');
	}

	function setActivatedAt($activatedAt) {
		if ($activatedAt) {
			$this->activatedAt = $this->sanitize($activatedAt, ['string', 'trim']);
		}
	}

	function setActivationToken($activationToken) {
		$this->activationToken = $activationToken;
	}

	function setPasswordResetToken($passwordResetToken) {
		$this->passwordResetToken = $passwordResetToken;
	}

	function setDeposit($deposit) {
		$this->deposit = filter_var($deposit, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setCompany($company) {
		if ($company) {
			$this->company = $this->sanitize($company, ['string', 'trim']);
		}
	}

	function setGender($gender) {
		if ($gender && in_array($gender, static::GENDERS)) {
			$this->gender = $gender;
		}
	}

	function setDateOfBirth($dateOfBirth) {
		if ($dateOfBirth) {
			$this->dateOfBirth = $this->sanitize($dateOfBirth, ['string', 'trim']);
		}
	}

	function setNewAvatar(?File $newAvatar) {
		if ($newAvatar && $newAvatar->getTempName() && $newAvatar->getSize() && !$newAvatar->getError()) {
			$this->newAvatar = $newAvatar;
		}
	}

	function setThumbnails(?array $thumbnails = null) {
		$this->thumbnails = $thumbnails;
	}

	function setOpenOnSunday($openOnSunday) {
		$this->openOnSunday = filter_var($openOnSunday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setOpenOnMonday($openOnMonday) {
		$this->openOnMonday = filter_var($openOnMonday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setOpenOnTuesday($openOnTuesday) {
		$this->openOnTuesday = filter_var($openOnTuesday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setOpenOnWednesday($openOnWednesday) {
		$this->openOnWednesday = filter_var($openOnWednesday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setOpenOnThursday($openOnThursday) {
		$this->openOnThursday = filter_var($openOnThursday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setOpenOnFriday($openOnFriday) {
		$this->openOnFriday = filter_var($openOnFriday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setOpenOnSaturday($openOnSaturday) {
		$this->openOnSaturday = filter_var($openOnSaturday, FILTER_VALIDATE_INT, FILTER_NULL_ON_FAILURE) ?? 0;
	}

	function setBusinessOpeningHour($businessOpeningHour) {
		if ($businessOpeningHour) {
			$this->businessOpeningHour = $businessOpeningHour;
		}
	}

	function setBusinessClosingHour($businessClosingHour) {
		if ($businessClosingHour) {
			$this->businessClosingHour = $businessClosingHour;
		}
	}

	function setDeliveryHours($deliveryHours) {
		if ($deliveryHours) {
			$this->deliveryHours = is_array($deliveryHours) ? array_filter($deliveryHours, fn($hour) => $hour >= $this->businessOpeningHour && $hour <= $this->businessClosingHour) : null;
		}
	}

	function setLatitude($latitude) {
		$this->latitude = $this->sanitize($latitude, 'float') ?: null;
	}

	function setLongitude($longitude) {
		$this->longitude = $this->sanitize($longitude, 'float') ?: null;
	}

	function setDeliveryMaxDistance($deliveryMaxDistance) {
		$this->deliveryMaxDistance = $this->sanitize($deliveryMaxDistance, 'int') ?: 0;
	}

	function setDeliveryFreeDistance($deliveryFreeDistance) {
		$this->deliveryFreeDistance = $this->sanitize($deliveryFreeDistance, 'int') ?: 0;
	}

	function setDeliveryRate($deliveryRate) {
		$this->deliveryRate = $this->sanitize($deliveryRate, 'int') ?: 0;
	}

	#[\Override]
	function beforeValidationOnCreate() {
		parent::beforeValidationOnCreate();
		$random               = new Random;
		$this->status         = UserStatus::Hold->value;
		$this->registrationIp = $this->getDI()->getRequest()->getClientAddress();
		do {
			$this->activationToken = $random->hex(16);
			if (!static::findFirstByActivationToken($this->activationToken)) {
				break;
			}
		} while (1);
		do {
			$this->apiKey = $random->hex(16);
			if (!static::findFirstByApiKey($this->apiKey)) {
				break;
			}
		} while (1);
		$this->openOnSunday    ??= 0;
		$this->openOnMonday    ??= 0;
		$this->openOnTuesday   ??= 0;
		$this->openOnWednesday ??= 0;
		$this->openOnThursday  ??= 0;
		$this->openOnFriday    ??= 0;
		$this->openOnSaturday  ??= 0;
	}

	function beforeValidation() {
		$this->roleId = $this->role->id;
		if (!$this->id || $this->newPassword) {
			$this->password = $this->getDI()->getShared('security')->hash((string) $this->newPassword);
		}
		if ($this->roleId != Role::MERCHANT) {
			$this->minimumPurchase = 0;
			$this->adminFee        = 0;
			$this->merchantNote    = null;
		}
		if (!is_int($this->accumulationDivisor)) {
			$this->accumulationDivisor = 0;
		}
		if (!$this->deviceToken) {
			$this->deviceToken = null;
		}
	}

	function validation() {
		$validator = new Validation;
		$maxSize   = $this->_uploadConfig->maxSize;
		$validator->add(['name', 'mobilePhone', 'deposit'], new PresenceOf([
			'message' => [
				'name'        => 'nama harus diisi',
				'mobilePhone' => 'nomor HP harus diisi',
				'deposit'     => 'deposit harus diisi',
			],
		]));
		$validator->add('name', new Regex([
			'pattern' => "/^[A-Za-z'\. ]+$/",
			'message' => 'nama tidak valid',
		]));
		$validator->add('mobilePhone', new Regex([
			'pattern' => '/^(\+?0?62)?0?8\d{8,11}$/',
			'message' => 'nomor HP tidak valid',
		]));
		if ($this->deviceToken) {
			$validator->add('deviceToken', new Uniqueness([
				'message' => 'token notifikasi sudah terdaftar',
			]));
		}
		if ($this->roleId == Role::MERCHANT) {
			$validator->add('company', new PresenceOf(['message' => 'nama toko harus diisi']));
			$validator->add(['businessOpeningHour', 'businessClosingHour'], new PresenceOf([
				'message' => [
					'businessOpeningHour' => 'jam mulai operasional harus diisi',
					'businessClosingHour' => 'jam tutup operasional harus diisi',
				],
			]));
			$validator->add(['businessOpeningHour', 'businessClosingHour'], new Between([
				'minimum' => [
					'businessOpeningHour' => static::BUSINESS_HOURS['opening'],
					'businessClosingHour' => static::BUSINESS_HOURS['opening'],
				],
				'maximum' => [
					'businessOpeningHour' => static::BUSINESS_HOURS['closing'],
					'businessClosingHour' => static::BUSINESS_HOURS['closing'],
				],
				'message' => [
					'businessOpeningHour' => 'jam mulai operasional antara ' . static::BUSINESS_HOURS['opening'] . ' dan ' . static::BUSINESS_HOURS['closing'],
					'businessClosingHour' => 'jam tutup operasional antara ' . static::BUSINESS_HOURS['opening'] . ' dan ' . static::BUSINESS_HOURS['closing'],
				],
			]));
			$validator->add('minimumPurchase', new Callback([
				'callback' => fn($data) => filter_var($data->minimumPurchase, FILTER_VALIDATE_INT) !== false && $data->minimumPurchase >= 0,
				'message'  => 'minimal order harus diisi angka, minimal 0',
			]));
			$validator->add('adminFee', new Callback([
				'callback' => fn($data) => filter_var($data->adminFee, FILTER_VALIDATE_INT) !== false && $data->adminFee >= 0,
				'message'  => 'biaya administrasi harus diisi angka, minimal 0',
			]));
		}
		if (($this->getSnapshotData()['mobilePhone'] ?? null) != $this->mobilePhone) {
			$validator->add('mobilePhone', new Uniqueness([
				'message' => 'nomor HP sudah terdaftar',
			]));
		}
		if (!$this->id || $this->changePassword || $this->newPassword || $this->newPasswordConfirmation) {
			$validator->add(['newPassword', 'newPasswordConfirmation'], new PresenceOf([
				'message' => [
					'newPassword'             => 'password harus diisi',
					'newPasswordConfirmation' => 'konfirmasi password baru harus diisi',
				],
			]));
			$validator->add('newPassword', new Confirmation([
				'with'    => 'newPasswordConfirmation',
				'message' => 'password pertama dan kedua harus sama',
			]));
		}
		if ($this->email) {
			$validator->add('email', new Email([
				'message' => 'email tidak valid',
			]));
			$validator->add('email', new Uniqueness([
				'convert' => function(array $values) : array {
					$values['email'] = strtolower($values['email']);
					return $values;
				},
				'message' => 'email sudah ada',
			]));
		}
		if ($this->dateOfBirth) {
			$validator->add('dateOfBirth', new Date([
				'format'  => 'Y-m-d',
				'message' => 'tanggal lahir tidak valid',
			]));
		}
		$validator->add('deposit', new Numericality([
			'message' => 'deposit harus dalam bentuk angka',
		]));
		if ($this->newAvatar) {
			$validator->add('newAvatar', new Callback([
				'callback' => fn($data) => $data->newAvatar->getSize() <= intval($maxSize) * 1024 ** 2,
				'message' => 'ukuran gambar maksimal ' . $maxSize,
			]));
			$validator->add('newAvatar', new Callback([
				'callback' => fn($data) => in_array($data->newAvatar->getRealType(), ['image/jpeg', 'image/png']),
				'message' => 'format gambar harus JPG atau PNG',
			]));
		}
		return $this->validate($validator);
	}

	function beforeSave() {
		$this->deliveryHours = is_array($this->deliveryHours) ? (implode(',', array_filter($this->deliveryHours)) ?: null) : null;
		if ($this->newAvatar) {
			if (!$this->avatar) {
				$random = new Random;
				do {
					$this->avatar = $random->hex(16) . '.jpg';
					if (!is_readable($this->_uploadConfig->path . $this->avatar) && !static::findFirstByAvatar($this->avatar)) {
						break;
					}
				} while (1);
			} else {
				unlink($this->_uploadConfig->path . $this->avatar);
			}
			foreach ((array) $this->thumbnails as $thumbnail) {
				unlink($this->_uploadConfig->path . $thumbnail);
			}
			$this->thumbnails = [];
		}
		$this->thumbnails = is_array($this->thumbnails) ? (implode(',', array_filter($this->thumbnails)) ?: null) : null;
		if ($this->roleId != Role::MERCHANT) {
			$this->accumulationDivisor = 0;
		}
	}

	function afterSave() {
		$this->thumbnails    = array_filter(explode(',', (string) $this->thumbnails));
		$this->deliveryHours = array_filter(explode(',', (string) $this->deliveryHours));
		if ($this->newAvatar) {
			$avatar = $this->_uploadConfig->path . $this->avatar;
			$this->newAvatar->moveTo($avatar);
			$imagick = new Imagick($avatar);
			$imagick->setInterlaceScheme(Imagick::INTERLACE_PLANE);
			$imagick->writeImage($avatar);
		}
		if ($this->roleId == Role::MERCHANT) {
			$this->getDI()->getDb()->execute("UPDATE users SET keywords = TO_TSVECTOR('simple', company) WHERE id = {$this->id}");
		}
	}

	function beforeDelete() {
		if (!$this->avatar) {
			return;
		}
		$this->thumbnails   = (array) $this->thumbnails;
		$this->thumbnails[] = $this->avatar;
		foreach ($this->thumbnails as $thumbnail) {
			unlink($this->_uploadConfig->path . $thumbnail);
		}
	}

	function afterFetch() {
		$this->thumbnails    = array_filter(explode(',', (string) $this->thumbnails));
		$this->deliveryHours = array_filter(explode(',', (string) $this->deliveryHours));
	}

	function getThumbnail(int $width, int $height, ?string $defaultAvatar = null) {
		$avatar = $this->avatar ?? $defaultAvatar;
		if (!$avatar) {
			return null;
		}
		$thumbnail = strtr($avatar, ['.jpg' => $width . $height . '.jpg']);
		if (!in_array($thumbnail, $this->thumbnails)) {
			$imagick = new Imagick($this->_uploadConfig->path . $avatar);
			$imagick->cropThumbnailImage($width, $height);
			$imagick->setInterlaceScheme(Imagick::INTERLACE_PLANE);
			$imagick->writeImage($this->_uploadConfig->path . $thumbnail);
			if ($this->avatar) {
				$this->thumbnails[] = $thumbnail;
				$this->skipAttributes(['updatedBy', 'updatedAt']);
				$this->update();
			}
		}
		return $thumbnail;
	}

	function deleteAvatar() {
		$this->beforeDelete();
		$this->assign(['avatar' => null, 'thumbnails' => null])->update();
	}

	function activate() {
		return $this->assign([
			'status'          => UserStatus::Active->value,
			'activationToken' => null,
			'activatedAt'     => $this->getDI()->getCurrentDatetime()->format('Y-m-d H:i:s'),
		])->update();
	}

	function suspend() {
		return $this->assign([
			'status' => UserStatus::Suspended->value,
		])->update();
	}

	function reactivate() {
		return $this->assign([
			'status' => UserStatus::Active->value,
		])->update();
	}

	function businessDays() {
		$businessDays = [
			$this->openOnMonday    ? 'Senin'  : ',',
			$this->openOnTuesday   ? 'Selasa' : ',',
			$this->openOnWednesday ? 'Rabu'   : ',',
			$this->openOnThursday  ? 'Kamis'  : ',',
			$this->openOnFriday    ? 'Jumat'  : ',',
			$this->openOnSaturday  ? 'Sabtu'  : ',',
			$this->openOnSunday    ? 'Minggu' : ',',
		];
		return trim(preg_replace(['/\,+/', '/([a-z])([A-Z])/', '/([A-Za-z]+)(-[A-Za-z]+)+(-[A-Za-z]+)/'], [',', '\1-\2', '\1\3'], implode('', $businessDays)), ',') ?: '-';
	}

	function deliveryHours() {
		$businessHours = range($this->businessOpeningHour, $this->businessClosingHour);
		foreach ($businessHours as &$hour) {
			if (!in_array($hour, (array) $this->deliveryHours)) {
				$hour = ',';
			} else {
				$hour .= '.00';
			}
		}
		$deliveryHours = trim(preg_replace(['/\,+/', '/(0)([1-9])/', '/([1-2]?[0-9]\.00)(-[1-2]?[0-9]\.00)+(-[1-2]?[0-9]\.00)/'], [',', '\1-\2', '\1\3'], implode('', $businessHours)), ',');
		return $deliveryHours ? $deliveryHours . ' WIB' : '-';
	}

	function sendPasswordResetToken() {
		$random = new Random;
		do {
			$passwordResetToken = $random->hex(3);
			if (!static::findFirstByPasswordResetToken($passwordResetToken)) {
				break;
			}
		} while (1);
		$this->setPasswordResetToken($passwordResetToken);
		$this->save();
		$sms = new Sms([
			'body'      => 'Token password Anda: ' . $passwordResetToken,
			'createdBy' => $this->id,
		]);
		return $sms->send([$this]);
	}

	function resetPassword($newPassword) {
		$this->setNewPassword($newPassword);
		$this->setNewPasswordConfirmation($newPassword);
		$this->setPasswordResetToken(null);
		return $this->update();
	}

	function totalNewNotifications() {
		return $this->countNotifications('Application\Models\NotificationRecipient.readAt IS NULL');
	}

	function totalNewOrders() {
		return $this->role->name === 'Merchant' ? $this->countMerchantOrders('status = 0') : $this->countBuyerOrders('status = 0');
	}
}