<?php

namespace Application\Api\V3\Merchant;

use Application\Models\BankAccount;
use Exception;

class BankAccountsController extends ControllerBase {
	function indexAction() {
		try {
			$bankAccounts = [];
			foreach (BankAccount::find(['published = 1', 'columns' => 'id, bank, number, holder']) as $bankAccount) {
				$bankAccounts[] = $bankAccount;
			}
			$this->_response['status']                = 1;
			$this->_response['data']['banks']         = BankAccount::BANKS;
			$this->_response['data']['bank_accounts'] = $bankAccounts;
		} catch (Exception $e) {
			$this->_response['message'] = $e->getMessage();
		}
		$this->response->setJsonContent($this->_response, JSON_UNESCAPED_SLASHES);
		return $this->response;
	}
}