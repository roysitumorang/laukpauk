<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/cities/index/province_id:{{ province.id }}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}">Daftar Kabupaten / Kota</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/provinces">Daftar Propinsi</a></li>
			<li class="breadcrumb-item active" aria-current="page">{{ province.name }}</li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Kabupaten / Kota</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Kabupaten / Kota di Propinsi {{ province.name }}</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_province', ['activeTab': activeTab, 'province': province]) }}
		<div class="tab-content">
			<div id="cities" class="tab-pane active">
				{{ flashSession.output() }}
				<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/admin/cities/create/province_id:{{ province.id }}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}" class="new">Tambah Kabupaten / Kota</a></p>
				{{ partial('partials/list_cities', ['pages': pages, 'pagination': pagination, 'province': province, 'cities': cities]) }}
			</div>
		</div>
	</div>
	</div>
</div>
