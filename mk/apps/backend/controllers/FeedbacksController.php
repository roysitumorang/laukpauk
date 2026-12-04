<?php

namespace Application\Backend\Controllers;

use Application\Models\Feedback;
use Phalcon\Paginator\Adapter\QueryBuilder;

class FeedbacksController extends ControllerBase {
	function indexAction() {
		$limit       = $this->config->perPage;
		$currentPage = $this->dispatcher->getParam('page', 'int') ?: 1;
		$offset      = ($currentPage - 1) * $limit;
		$paginator   = new QueryBuilder([
			'builder' => $this->modelsManager->createBuilder(['order' => 'id DESC'])->from(Feedback::class),
			'limit'   => $limit,
			'page'    => $currentPage,
		]);
		$page      = $paginator->paginate();
		$pages     = $this->_setPaginationRange($page);
		$feedbacks = [];
		foreach ($page->items as $item) {
			$item->writeAttribute('rank', ++$offset);
			$feedbacks[] = $item;
		}
		$this->view->menu      = $this->_menu('Mailbox');
		$this->view->feedbacks = $feedbacks;
		$this->view->page      = $page;
		$this->view->pages     = $pages;
	}
}