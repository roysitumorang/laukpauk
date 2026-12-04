<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
use Imagick;
use Phalcon\Encryption\Security\Random;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\File;
use Phalcon\Filter\Validation\Validator\PresenceOf;
use Phalcon\Filter\Validation\Validator\Uniqueness;

#[Source('product_categories')]
class ProductCategory extends ModelBase {
	const array THUMBNAIL_WIDTHS = [120, 300];

	public $id;
	public $name;
	public $permalink;
	public $newPermalink;
	public $picture;
	public $newPicture;
	public $thumbnails;
	public $published;
	public $description;
	public $metaTitle;
	public $metaKeyword;
	public $metaDesc;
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
		$this->hasMany('id', Product::class, 'productCategoryId', ['alias' => 'products']);
	}

	function setName(string $name) {
		$this->name = $this->sanitize($name, ['string', 'trim']);
	}

	function setNewPermalink(?string $newPermalink) {
		$this->newPermalink = $newPermalink;
	}

	function setNewPicture(?array $newPicture) {
		if ($newPicture && $newPicture['tmp_name'] && $newPicture['size'] && !$newPicture['error']) {
			$this->newPicture = $newPicture;
		}
	}

	function setThumbnails(?array $thumbnails = null) {
		$this->thumbnails = array_filter($thumbnails ?? []);
	}

	function setPublished(?int $published = null) {
		$this->published = $published ?? 0;
	}

	function setDescription(string $description) {
		$this->description = $this->sanitize($description, 'string');
	}

	function setMetaTitle(string $metaTitle) {
		$this->metaTitle = $this->sanitize($metaTitle ?: $this->name, ['string', 'trim']);
	}

	function setMetaKeyword(string $metaKeyword) {
		$this->metaKeyword = $this->sanitize($metaKeyword ?: $this->name, ['string', 'trim']);
	}

	function setMetaDesc(string $metaDesc) {
		$this->metaDesc = substr(str_replace(["\r", "\n"], ['', ' '], $this->sanitize($metaDesc, ['string', 'trim'])), 0, 160);
	}

	function thumbnail(int $width) {
		return '/assets/image/' . ($this->picture && in_array($width, static::THUMBNAIL_WIDTHS) ? str_replace('.jpg', $width . '.jpg', $this->picture) : 'no_picture_120.png');
	}

	function validation() {
		$validator = new Validation;
		$validator->add('name', new PresenceOf([
			'message' => 'nama harus diisi',
		]));
		$validator->add('name', new Uniqueness([
			'convert' => function(array $values) : array {
				$values['name'] = strtolower($values['name']);
				return $values;
			},
			'message' => 'nama sudah ada',
		]));
		if (!$this->id || $this->newPermalink) {
			$validator->add('newPermalink', new Uniqueness([
				'attribute' => 'permalink',
				'message'   => 'permalink sudah ada',
			]));
		}
		if ($this->newPicture) {
			$maxSize = $this->_uploadConfig->maxSize;
			$validator->add('newPicture', new File([
				'maxSize'      => $maxSize,
				'messageSize'  => 'ukuran file maksimal ' . $maxSize,
				'allowedTypes' => ['image/jpeg', 'image/png'],
				'messageType'  => 'format gambar harus JPG atau PNG',
			]));
		}
		return $this->validate($validator);
	}

	function beforeValidation() {
		$this->permalink = preg_replace(['/[^\w]/', '/_/', '/[-]+/'], '-', $this->newPermalink ? $this->sanitize($this->newPermalink, ['striptags', 'trim', 'lower']) : strtolower($this->name));
	}

	function beforeSave() {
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
				$path = $this->_uploadConfig->path . $file;
				in_array($file, $this->thumbnails) || $this->thumbnails[] = $file;
				$thumbnail = clone $image;
				$thumbnail->thumbnailImage($width, 0);
				$thumbnail->setInterlaceScheme(Imagick::INTERLACE_PLANE);
				$thumbnail->writeImage($path);
			}
			$image->writeImage($this->_uploadConfig->path . $this->picture);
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
			unlink($this->_uploadConfig->path . $thumbnail);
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
			unlink($this->_uploadConfig->path . $thumbnail);
		}
		$this->picture = null;
		$this->thumbnails = null;
		$this->save();
	}

	function getProducts($parameters = null) {
		return $this->getRelated('products', $parameters);
	}
}