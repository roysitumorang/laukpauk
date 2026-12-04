<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Imagick;
use Phalcon\Encryption\Security\Random;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\{Between, Digit, File, PresenceOf, Uniqueness};

#[Source('sale_packages')]
class SalePackage extends ModelBase {
	const array THUMBNAIL_WIDTHS = [120, 300];

	public $id;
	public $userId;
	public $name;
	public $price;
	public $stock;
	public $picture;
	public $newPicture;
	public $thumbnails;
	public $keywords;
	public $published;
	public $createdBy;
	public $createdAt;
	public $updatedBy;
	public $updatedAt;

	#[\Override]
	function initialize() {
		parent::initialize();
		$this->belongsTo('userId', User::class, 'id', [
			'alias'      => 'user',
			'reusable'   => true,
			'foreignKey' => [
				'allowNulls' => false,
				'message'    => 'penjual harus diisi',
			],
		]);
		$this->hasManyToMany('id', SalePackageProduct::class, 'salePackageId', 'userProductId', UserProduct::class, 'id', ['alias' => 'userProducts']);
		$this->hasManyToMany('id', OrderProduct::class, 'salePackageId', 'orderId', Order::class, 'id', ['alias' => 'orders']);
	}

	function setName(string $name) {
		$this->name = $name;
	}

	function setPrice(string $price) {
		$this->price = $price;
	}

	function setStock(string $stock) {
		$this->stock = $stock;
	}

	function setNewPicture($newPicture) {
		if (is_array($newPicture) && $newPicture['tmp_name'] && $newPicture['size'] && !$newPicture['error']) {
			$this->newPicture = $newPicture;
		}
	}

	function setPublished(string $published) {
		$this->published = $published;
	}

	function validation() {
		$validator = new Validation;
		$validator->add(['name', 'price', 'stock'], new PresenceOf([
			'message' => [
				'name'  => 'nama harus diisi',
				'price' => 'harga harus diisi',
				'stock' => 'stok harus diisi',
			]
		]));
		$validator->add(['price', 'stock'], new Digit([
			'message' => [
				'price' => 'harga dalam bentuk angka',
				'stock' => 'stok dalam bentuk angka',
			]
		]));
		$validator->add(['userId', 'name'], new Uniqueness([
			'message' => 'nama sudah ada',
		]));
		$validator->add('published', new Between([
			'minimum' => 0,
			'maximum' => 1,
			'message' => 'tampilkan harus antara 0 and 1',
		]));
		if ($this->newPicture) {
			$maxSize = $this->getDI()->getConfig()->upload->maxSize;
			$validator->add('newPicture', new File([
				'maxSize'      => $maxSize,
				'messageSize'  => 'ukuran file maksimal ' . $maxSize,
				'allowedTypes' => ['image/jpeg', 'image/png'],
				'messageType'  => 'format gambar harus JPG atau PNG',
			]));
		}
		return $this->validate($validator);
	}

	function beforeSave() {
		$this->name     = implode(' ', preg_split('/\s/', $this->name, -1, PREG_SPLIT_NO_EMPTY));
		$this->keywords = $this->getDI()->getDb()->fetchColumn("SELECT TO_TSVECTOR('simple', '{$this->name}')");
		if ($this->newPicture) {
			if (!$this->picture) {
				$random = new Random;
				do {
					$this->picture = $random->hex(16) . '.jpg';
					if (!static::findFirstByPicture($this->picture)) {
						break;
					}
				} while (1);
			}
			$image = new Imagick($this->newPicture['tmp_name']);
			$image->setInterlaceScheme(Imagick::INTERLACE_PLANE);
			$this->thumbnails = (array) $this->thumbnails;
			foreach (static::THUMBNAIL_WIDTHS as $width) {
				$file = strtr($this->picture, ['.jpg' => $width . '.jpg']);
				in_array($file, $this->thumbnails) || $this->thumbnails[] = $file;
				$thumbnail = clone $image;
				$thumbnail->thumbnailImage($width, 0);
				$thumbnail->writeImage($this->getDI()->getConfig()->upload->path . $file);
			}
			$image->thumbnailImage(512, 0);
			$image->writeImage($this->getDI()->getConfig()->upload->path . $this->picture);
			unlink($this->newPicture['tmp_name']);
		}
		$this->thumbnails = is_array($this->thumbnails) ? (implode(',', array_filter($this->thumbnails)) ?: null) : null;
	}

	function beforeDelete() {
		if (!$this->picture) {
			return;
		}
		$this->thumbnails   = (array) $this->thumbnails;
		$this->thumbnails[] = $this->picture;
		foreach ($this->thumbnails as $thumbnail) {
			unlink($this->getDI()->getConfig()->upload->path . $thumbnail);
		}
	}

	function afterFetch() {
		$this->thumbnails = explode(',', (string) $this->thumbnails);
	}

	function deletePicture() {
		if (!$this->picture) {
			return;
		}
		$this->thumbnails   = (array) $this->thumbnails;
		$this->thumbnails[] = $this->picture;
		foreach ($this->thumbnails as $thumbnail) {
			unlink($this->getDI()->getConfig()->upload->path . $thumbnail);
		}
		$this->picture = null;
		$this->thumbnails = null;
		$this->save();
	}
}