<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/villages/update/{{ village.id }}/subdistrict_id:{{ subdistrict.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">Update Kelurahan</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/provinces">Daftar Propinsi</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ province.name }}</li>
			<li class="breadcrumb-item"><a href="/admin/cities/index/province_id:{{ province.id }}">Daftar Kabupaten / Kota</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ city.name }}</li>
			<li class="breadcrumb-item"><a href="/admin/subdistricts/index/city_id:{{ city.id }}">Daftar Kecamatan</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ subdistrict.name }}</li>
			<li class="breadcrumb-item active" aria-current="page">Update Kelurahan</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Kelurahan di Kecamatan {{ subdistrict.name }}, {{ city.type }} {{ city.name }}, Propinsi {{ province.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_province', ['activeTab': activeTab]) }}
		<div class="tab-content">
			<div id="cities" class="tab-pane active">
				{{ partial('partials/form_village', ['action': '/admin/villages/update/' ~ village.id ~ '/subdistrict_id:' ~ subdistrict.id, 'pages': pages, 'page': page, 'subdistrict': subdistrict, 'villages': villages, 'village': village]) }}
			</div>
		</div>
	</div>
	</div>
</div>
