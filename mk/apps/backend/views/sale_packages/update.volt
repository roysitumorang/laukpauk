<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/users/{{ user.id }}/sale_packages/{{ salePackage.id }}/update">Edit Paket Belanja</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/users">Daftar Member</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}">{{ user.name }}</a></li>
			<li class="breadcrumb-item"><a href="/admin/users/{{ user.id }}/sale_packages">Daftar Paket Belanja</a></li>
			<li class="breadcrumb-item active" aria-current="page">Edit Paket Belanja</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Edit Paket Belanja {{ user.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_user', ['user': user, 'expand': 'sale_packages']) }}
		<div class="tab-content">
			<div id="sale_packages" class="tab-pane active">
				{{ partial('partials/form_sale_package', ['action': '/admin/users/' ~ user.id ~ '/sale_packages/' ~ salePackage.id ~ '/update', 'page': page, 'salePackage': salePackage, 'products': products]) }}
			</div>
		</div>
	</div>
	</div>
</div>
