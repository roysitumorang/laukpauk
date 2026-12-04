<?php

namespace Application\Frontend\Controllers;

use Application\Models\LoginHistory;
use Application\Models\Role;
use Application\Models\User;

class SessionsController extends ControllerBase {
	function createAction() {
		if ($this->session->get('user_id')) {
			return $this->response->redirect('/home');
		}
		$nextUrl     = $this->request->getQuery('next');
		$mobilePhone = null;
		if ($this->request->isPost()) {
			$mobilePhone = $this->request->getPost('mobile_phone', 'string');
			$password    = $this->request->getPost('password');
			$errors      = [];
			if (!$this->security->checkToken()) {
				$errors[] = 'Token form tidak valid';
			}
			if (!$mobilePhone) {
				$errors[] = 'Nomor HP harus diisi';
			}
			if (!$password) {
				$errors[] = 'Password harus diisi';
			}
			if (!$errors) {
				$user = User::findFirst(['status = 1 AND mobilePhone = ?0 AND roleId = ?1', 'bind' => [
					$mobilePhone,
					Role::MERCHANT,
				]]);
				if ($user && $user->verifyPassword($password)) {
					$loginHistory         = new LoginHistory;
					$loginHistory->userId = $user->id;
					$loginHistory->create();
					$this->session->set('user_id', $user->id);
					return $this->response->redirect($nextUrl ?: '/home');
				}
				$errors[] = 'Nomor HP dan/atau password salah';
			}
			foreach ($errors as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->mobilePhone = $mobilePhone;
		$this->view->tokenKey    = $this->security->getTokenKey();
		$this->view->token       = $this->security->getToken();
		$this->view->nextUrl     = $nextUrl;
	}

	function deleteAction() {
		if ($this->session->get('user_id')) {
			$this->session->remove('user_id');
			$this->flashSession->success('Anda sudah logout dari IP: ' . $this->request->getClientAddress());
		}
		return $this->response->redirect('/sessions/create');
	}
}