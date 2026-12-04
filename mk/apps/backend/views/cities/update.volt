<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/cities/create/province_id:{{ province.id }}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}">Update Kabupaten / Kota</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/provinces">Daftar Propinsi</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ province.name }}</li>
			<li class="breadcrumb-item active" aria-current="page">Update Kabupaten / Kota</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Kabupaten / Kota di Propinsi {{ province.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_province', ['activeTab': activeTab, 'province': province]) }}
		<div class="tab-content">
			<div id="cities" class="tab-pane active">
				{{ partial('partials/form_city', ['action': '/admin/cities/update/' ~ city.id ~ '/province_id:' ~ province.id, 'pages': pages, 'pagination': pagination, 'province': province, 'cities': cities, 'types': types]) }}
			</div>
		</div>
	</div>
	</div>
</div>
