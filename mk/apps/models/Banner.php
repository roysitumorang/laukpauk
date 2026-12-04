<?php

namespace Application\Models;

use Phalcon\Annotations\Models\MetaData\Source;
Use Imagick;
use Phalcon\Http\Request\File;
use Phalcon\Encryption\Security\Random;
use Phalcon\Filter\Validation;
use Phalcon\Filter\Validation\Validator\Callback;

#[Source('banners')]
class Banner extends ModelBase {
	public $id;
	public $published;
	public $file;
	public $newFile;
	public $thumbnails;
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
	}

	function setPublished($published) {
		$this->published = $published;
	}

	function setNewFile(?File $newFile) {
		if ($newFile && $newFile->getTempName() && $newFile->getSize() && !$newFile->getError()) {
			$this->newFile = $newFile;
		}
	}

	function setThumbnails(?array $thumbnails = null) {
		$this->thumbnails = array_filter($thumbnails ?? []);
	}

	function validation() {
		$validator = new Validation;
		$maxSize   = $this->_uploadConfig->maxSize;
		if (!$this->id || $this->newFile) {
			$validator->add('newFile', new Callback([
				'callback' => fn($data) => $data->newFile instanceof File && $data->newFile->getTempName() && is_uploaded_file($data->newFile->getTempName()),
				'message' => 'gambar harus diisi',
			]));
			$validator->add('newFile', new Callback([
				'callback' => fn($data) => $data->newFile instanceof File && $data->newFile->getSize() <= intval($maxSize) * 1024 ** 2,
				'message' => 'ukuran gambar maksimal ' . $maxSize,
			]));
			$validator->add('newFile', new Callback([
				'callback' => fn($data) => $data->newFile instanceof File && in_array($data->newFile->getRealType(), ['image/jpeg', 'image/png']),
				'message' => 'format gambar harus JPG atau PNG',
			]));
		}
		return $this->validate($validator);
	}

	function beforeCreate() {
		$random = new Random;
		do {
			$this->file = $random->hex(16) . '.jpg';
			if (!is_readable($this->_uploadConfig->path . $this->file) && !static::findFirstByFile($this->file)) {
				break;
			}
		} while (1);
	}

	function beforeUpdate() {
		if ($this->newFile) {
			$this->thumbnails   = (array) $this->thumbnails;
			$this->thumbnails[] = $this->file;
			foreach ($this->thumbnails as $thumbnail) {
				unlink($this->_uploadConfig->path . $thumbnail);
			}
			$this->thumbnails = [];
		}
		$this->thumbnails = is_array($this->thumbnails) ? (implode(',', array_filter($this->thumbnails)) ?: null) : null;
	}

	function afterSave() {
		$this->thumbnails = array_filter(explode(',', (string) $this->thumbnails));
		if (!$this->newFile) {
			return true;
		}
		$file = $this->_uploadConfig->path . $this->file;
		$this->newFile->moveTo($file);
		$image = new Imagick($file);
		$image->setInterlaceScheme(Imagick::INTERLACE_PLANE);
		$image->writeImage($file);
	}

	function beforeDelete() {
		$this->thumbnails   = (array) $this->thumbnails;
		$this->thumbnails[] = $this->file;
		foreach ($this->thumbnails as $thumbnail) {
			unlink($this->_uploadConfig->path . $thumbnail);
		}
	}

	function afterFetch() {
		$this->thumbnails = array_filter(explode(',', (string) $this->thumbnails));
	}

	function getThumbnail(int $width, int $height) {
		$thumbnail = strtr($this->file, ['.jpg' => $width . $height . '.jpg']);
		if (!in_array($thumbnail, $this->thumbnails)) {
			$image = new Imagick($this->_uploadConfig->path . $this->file);
			$image->cropThumbnailImage($width, $height);
			$image->setInterlaceScheme(Imagick::INTERLACE_PLANE);
			$image->writeImage($this->_uploadConfig->path . $thumbnail);
			$this->thumbnails[] = $thumbnail;
			$this->skipAttributes(['updatedBy', 'updatedAt']);
			$this->update();
		}
		return $thumbnail;
	}
}