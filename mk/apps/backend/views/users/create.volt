<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/create">Tambah Member</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/create">Tambah Member</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Tambah Member</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'create_user']) }}
		<div class="tab-content">
			<div id="create_user" class="tab-pane active">
				{{ partial('partials/form_user', ['action': '/admin/users/create']) }}
			</div>
		</div>
	</div>
	</div>
</div>
