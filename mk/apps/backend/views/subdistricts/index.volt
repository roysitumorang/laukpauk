<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/subdistricts/index/city_id:{{ city.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}">Daftar Kecamatan</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/provinces">Daftar Propinsi</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ province.name }}</li>
			<li class="breadcrumb-item"><a href="/admin/cities/index/province_id:{{ province.id }}">Daftar Kabupaten / Kota</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ city.name }}</li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Kecamatan</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Kecamatan di {{ city.type }} {{ city.name }}, Propinsi {{ province.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_province', ['activeTab': activeTab, 'subdistrict': subdistrict]) }}
		<div class="tab-content">
			<div id="subdistricts" class="tab-pane active">
				{{ flashSession.output() }}
				<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/admin/subdistricts/create/city_id:{{ city.id }}{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" class="new">Tambah Kecamatan</a></p>
				{{ partial('partials/list_subdistricts', ['pages': pages, 'page': page, 'city': city, 'subdistricts': subdistricts]) }}
			</div>
		</div>
	</div>
	</div>
</div>
