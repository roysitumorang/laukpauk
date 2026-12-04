<?php

namespace Application\Api\V3\Buyer;

use Phalcon\Db\Enum as Db;

class ProductGroupsController extends ControllerBase {
	function indexAction() {
		$currentPage   = $this->dispatcher->getParam('page', 'int', 1);
		$searchQuery   = $this->dispatcher->getParam('keyword', 'string') ?: null;
		$limit         = 10;
		$productGroups = [];
		$query         = 'SELECT COUNT(1) FROM product_groups WHERE published = 1';
		$keywords      = '';
		if ($searchQuery) {
			$words = preg_split('/ /', strtolower($searchQuery), -1, PREG_SPLIT_NO_EMPTY);
			foreach ($words as $i => $word) {
				$keywords .= ($i > 0 ? ' & ' : '') . $word . ':*';
			}
			if ($keywords) {
				$query .= " AND keywords @@ TO_TSQUERY('{$keywords}')";
			}
		}
		$totalRows  = $this->db->fetchColumn($query);
		$totalPages = ceil($totalRows / $limit);
		$offset     = ($currentPage - 1) * $limit;
		$result     = $this->db->query(strtr($query, ['COUNT(1)' => 'name, url' . ($keywords ? ", TS_RANK(keywords, TO_TSQUERY('{$keywords}')) AS relevancy" : '')]) . ' ORDER BY ' . ($keywords ? 'relevancy DESC,' : '') . "name LIMIT {$limit} OFFSET {$offset}");
		$result->setFetchMode(Db::FETCH_OBJ);
		while ($row = $result->fetch()) {
			unset($row->relevancy);
			$productGroups[] = $row;
		}
		if (!$totalRows) {
			if ($keywords) {
				$this->_response['message'] = 'Resep tidak ditemukan.';
			} else if (!$totalPages) {
				$this->_response['message'] = 'Resep belum ada.';
			}
		} else {
			$this->_response['status'] = 1;
		}
		$this->_response['data']['product_groups'] = $productGroups;
		$this->response->setJsonContent($this->_response, JSON_NUMERIC_CHECK | JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}