<nav class="navbar navbar-dark bg-success sticky-top app-topbar" aria-label="Menu utama">
	<div class="container-fluid flex-nowrap">
		<button class="btn btn-success d-lg-none me-2" type="button" data-bs-toggle="offcanvas" data-bs-target="#sidebar" aria-controls="sidebar" aria-label="Buka menu">
			<i class="fa-solid fa-bars"></i>
		</button>
		<a class="navbar-brand fw-semibold me-auto text-truncate" href="/admin"><i class="fa-solid fa-store me-2"></i>LaukPauk.id <span class="fw-normal opacity-75">Admin</span></a>
		<div class="d-flex align-items-center gap-1" id="inbox">
			{{ partial('partials/inbox', ['unreadNotifications': unreadNotifications, 'unreadMessages': unreadMessages]) }}
		</div>
		<div class="dropdown ms-2">
			<button class="btn btn-success dropdown-toggle d-flex align-items-center gap-2" type="button" data-bs-toggle="dropdown" aria-expanded="false">
				<i class="fa-solid fa-circle-user fa-lg"></i>
				<span class="d-none d-md-inline text-start lh-sm">
					<span class="d-block small fw-semibold">{{ currentUser.name }}</span>
					<span class="d-block small opacity-75">{{ currentUser.role.name }}</span>
				</span>
			</button>
			<ul class="dropdown-menu dropdown-menu-end">
				<li><a class="dropdown-item" href="/admin/password/create"><i class="fa-solid fa-key fa-fw me-2"></i>Ganti Password</a></li>
				<li><hr class="dropdown-divider"></li>
				<li><a class="dropdown-item" href="/admin/sessions/delete"><i class="fa-solid fa-right-from-bracket fa-fw me-2"></i>Keluar</a></li>
			</ul>
		</div>
	</div>
</nav>
