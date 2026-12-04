<?php

namespace Application\Backend\Controllers;

use Application\Models\{LoginHistory, Role, User};

class SessionsController extends ControllerBase {
	function createAction() {
		if ($this->session->get('user_id')) {
			return $this->response->redirect('/admin/home');
		}
		$nextUrl = $this->request->getQuery('next');
		$email   = null;
		if ($this->request->isPost()) {
			$email    = $this->request->getPost('email', 'string');
			$password = $this->request->getPost('password');
			$errors   = [];
			if (!$this->security->checkToken()) {
				$errors[] = 'Token form tidak valid';
			}
			if (!$email) {
				$errors[] = 'Email harus diisi';
			}
			if (!$password) {
				$errors[] = 'Password harus diisi';
			}
			if (!$errors) {
				$user = User::findFirst(['status = 1 AND email = :email: AND roleId IN ({role_ids:array})', 'bind' => [
					'email'    => $email,
					'role_ids' => [Role::SUPER_ADMIN, Role::ADMIN],
				]]);
				if ($user && $user->verifyPassword($password)) {
					$loginHistory         = new LoginHistory;
					$loginHistory->userId = $user->id;
					$loginHistory->create();
					$this->session->set('user_id', $user->id);
					return $this->response->redirect($nextUrl ?: '/admin/home');
				}
				$errors[] = 'Email dan/atau password salah';
			}
			foreach ($errors as $error) {
				$this->flashSession->error($error);
			}
		}
		$this->view->setVars([
			'email'    => $email,
			'tokenKey' => $this->security->getTokenKey(),
			'token'    => $this->security->getToken(),
			'nextUrl'  => $nextUrl,
		]);
	}

	function deleteAction() {
		if ($this->session->get('user_id')) {
			$this->session->destroy();
			$this->flashSession->success('Anda sudah logout dari IP: ' . $this->request->getClientAddress());
		}
		return $this->response->redirect('/admin/sessions/create');
	}
}