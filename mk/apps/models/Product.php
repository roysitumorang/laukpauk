<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Imagick;
use Phalcon\Http\Request\File;
use Phalcon\Encryption\Security\Random;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Callback, InclusionIn, PresenceOf, StringLength, Uniqueness};

#[Source('products')]
class Product extends ModelBase {
	const array THUMBNAIL_WIDTHS = [120, 300];

	public $id;
	public $productCategoryId;
	public $name;
	public $description;
	public $stockUnit;
	public $picture;
	public $newPicture;
	public $thumbnails;
	public $published;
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
		$this->belongsTo('productCategoryId', ProductCategory::class, 'id', [
			'alias'      => 'category',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'kategori harus diisi',
			],
		]);
		$this->hasManyToMany('id', ProductGroupMember::class, 'productId', 'productGroupId', ProductGroup::class, 'id', ['alias' => 'groups']);
		$this->hasManyToMany('id', UserProduct::class, 'productId', 'userId', User::class, 'id', ['alias' => 'merchants']);
		$this->hasManyToMany('id', OrderProduct::class, 'productId', 'orderId', Order::class, 'id', ['alias' => 'orders']);
	}

	function setName($name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function setDescription($description) {
		if ($description) {
			$this->description = $this->sanitize($description, ['string', 'trim']);
		}
	}

	function setStockUnit($stockUnit) {
		$this->stockUnit = $this->sanitize($stockUnit, ['string', 'trim']);
	}

	function setNewPicture(?File $newPicture) {
		if ($newPicture && $newPicture->getTempName() && $newPicture->getSize() && !$newPicture->getError()) {
			$this->newPicture = $newPicture;
		}
	}

	function setPublished($published) {
		$this->published = $this->sanitize($published, 'int');
	}

	function thumbnail(int $width) {
		return '/assets/image/' . ($this->picture && in_array($width, static::THUMBNAIL_WIDTHS) ? str_replace('.jpg', $width . '.jpg', $this->picture) : 'no_picture_120.png');
	}

	function beforeValidation() {
		$this->published ??= 0;
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'stockUnit'], new PresenceOf([
			'message' => [
				'name'      => 'nama harus diisi',
				'stockUnit' => 'satuan harus diisi',
			],
		]));
		$validator->add('stockUnit', new StringLength([
			'min'            => 1,
			'max'            => 20,
			'messageMinimum' => 'satuan minimal 1 karakter',
			'messageMaximum' => 'satuan maksimal 20 karakter',
		]));
		$validator->add(['productCategoryId', 'name', 'stockUnit'], new Uniqueness([
			'message' => 'nama, satuan dan kategori sudah ada',
		]));
		if ($this->newPicture) {
			$maxSize = $this->_uploadConfig->maxSize;
			$validator->add('newPicture', new Callback([
				'callback' => fn($data) => $data->newPicture->getSize() <= intval($maxSize) * 1024 ** 2,
				'message' => 'ukuran gambar maksimal ' . $maxSize,
			]));
			$validator->add('newPicture', new Callback([
				'callback' => fn($data) => in_array($data->newPicture->getRealType(), ['image/jpeg', 'image/png']),
				'message' => 'format gambar harus JPG atau PNG',
			]));
		}
		$validator->add('published', new InclusionIn([
			'message' => 'tampilkan antara 0 atau 1',
			'domain'  => [0, 1],
		]));
		return $this->validate($validator);
	}

	function beforeSave() {
		if ($this->newPicture) {
			if (!$this->picture) {
				$random = new Random;
				do {
					$this->picture = $random->hex(16) . '.jpg';
					if (!is_readable($this->_uploadConfig->path . $this->picture) && !static::findFirstByPicture($this->picture)) {
						break;
					}
				} while (1);
			}
			$picture = $this->_uploadConfig->path . $this->picture;
			$this->newPicture->moveTo($picture);
			$image = new Imagick($picture);
			$image->setInterlaceScheme(Imagick::INTERLACE_PLANE);
			$this->thumbnails = (array) $this->thumbnails;
			foreach (static::THUMBNAIL_WIDTHS as $width) {
				$file = strtr($this->picture, ['.jpg' => $width . '.jpg']);
				in_array($file, $this->thumbnails) || $this->thumbnails[] = $file;
				$thumbnail = clone $image;
				$thumbnail->thumbnailImage($width, 0);
				$thumbnail->writeImage($this->_uploadConfig->path . $file);
			}
			$image->thumbnailImage(512, 0);
			$image->writeImage($picture);
		}
		$this->thumbnails  = is_array($this->thumbnails) ? (implode(',', array_filter($this->thumbnails)) ?: null) : null;
		$this->description = $this->description ?: null;
	}

	function beforeDelete() {
		if (!$this->picture) {
			return;
		}
		$this->thumbnails   = (array) $this->thumbnails;
		$this->thumbnails[] = $this->picture;
		foreach ($this->thumbnails as $thumbnail) {
			unlink($this->_uploadConfig->path . $thumbnail);
		}
	}

	function afterFetch() {
		$this->thumbnails = array_filter(explode(',', (string) $this->thumbnails));
	}

	function afterSave() {
		$this->thumbnails = array_filter(explode(',', (string) $this->thumbnails));
		$this->getDI()->getDb()->execute("UPDATE products a SET keywords = TO_TSVECTOR('simple', b.name || ' ' || a.name) FROM product_categories b WHERE a.product_category_id = b.id AND a.id = {$this->id}");
	}

	function deletePicture() {
		if (!$this->picture) {
			return;
		}
		$this->thumbnails   = (array) $this->thumbnails;
		$this->thumbnails[] = $this->picture;
		foreach ($this->thumbnails as $thumbnail) {
			unlink($this->_uploadConfig->path . $thumbnail);
		}
		$this->assign(['picture' => null, 'thumbnails' => null])->save();
	}
}