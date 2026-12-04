<?php

namespace Application\Api\V3\Merchant;

use Application\Models\UserProduct;
use Exception;
use Phalcon\Db\Enum as Db;

class ProductsController extends ControllerBase {
	function indexAction() {
		$categoryId  = $this->dispatcher->getParam('category_id', 'int');
		$page        = $this->dispatcher->getParam('page', 'int');
		$searchQuery = $this->dispatcher->getParam('keyword', 'string') ?: null;
		$limit       = 10;
		$params      = [];
		$keywords    = '';
		$products    = [];
		$query       = <<<QUERY
			SELECT
				COUNT(1)
			FROM
				user_product a
				JOIN products b ON a.product_id = b.id
			WHERE
				a.user_id = {$this->currentUser->id} AND
				b.published = 1
QUERY;
		if ($searchQuery) {
			$stopWords = preg_split('/,/', $this->db->fetchColumn("SELECT value FROM settings WHERE name = 'stop_words'"), -1, PREG_SPLIT_NO_EMPTY);
			$words     = array_values(array_diff(preg_split('/ /', strtolower($searchQuery), -1, PREG_SPLIT_NO_EMPTY), $stopWords));
			foreach ($words as $i => $word) {
				$keywords .= ($i > 0 ? ' & ' : '') . $word . ':*';
			}
			$keywords && $query .= " AND b.keywords @@ TO_TSQUERY('{$keywords}')";
		}
		if ($categoryId) {
			$query .= " AND b.product_category_id = {$categoryId}";
		}
		$totalProducts = $this->db->fetchColumn($query, $params);
		$totalPages    = ceil($totalProducts / $limit);
		$currentPage   = $page > 0 ? $page : 1;
		$offset        = ($currentPage - 1) * $limit;
		$result        = $this->db->query(strtr($query, ['COUNT(1)' => <<<QUERY
			a.id,
			b.name,
			a.price,
			a.stock,
			b.stock_unit,
			a.published,
			TS_RANK(b.keywords, TO_TSQUERY('{$keywords}')) AS relevancy
QUERY
		]) . " ORDER BY relevancy DESC, b.name LIMIT {$limit} OFFSET {$offset}", $params);
		$pictureRootUrl = 'http' . ($this->request->getScheme() === 'https' ? 's' : '') . '://' . $this->request->getHttpHost() . '/assets/image/';
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			unset($row->relevancy);
			$products[] = $row;
		}
		if (!$totalProducts) {
			if ($keywords) {
				$this->_response['message'] = 'Produk tidak ditemukan.';
			} else if (!$totalPages) {
				$this->_response['message'] = 'Produk belum ada.';
			}
		} else {
			$this->_response['status'] = 1;
		}
		$this->_response['data']['products'] = $products;
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}

	function saveAction() {
		try {
			if (!$this->request->isPost()) {
				throw new Exception('Request tidak valid!');
			}
			foreach ($this->post as $item) {
				$userProduct = UserProduct::findFirst(['userId = ?0 AND id = ?1', 'bind' => [$this->currentUser->id, $item->id]]);
				if (!$userProduct) {
					continue;
				}
				$userProduct->setPrice($item->price);
				$userProduct->setStock($item->stock);
				$userProduct->setPublished($item->published);
				$userProduct->update();
			}
			throw new Exception('Update produk berhasil!');
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response);
		return $this->response;
	}
}