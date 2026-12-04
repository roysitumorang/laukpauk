<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/provinces{% if page.current > 1%}/index/page:{{ page.current }}{% endif %}">Daftar Propinsi</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Daftar Propinsi</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Daftar Propinsi</h2>
</div>
<div class="card-body">
		<div>
		{{ partial('partials/tabs_province', ['activeTab': activeTab]) }}
		<div class="tab-content">
			<div id="provinces" class="tab-pane active">
				{{ flashSession.output() }}
				<p style="margin-left:5px"><i class="fa-solid fa-square-plus"></i>&nbsp;<a href="/admin/provinces/create{% if page.current > 1 %}/page:{{ page.current }}{% endif %}" class="new">Tambah Propinsi</a></p>
				{{ partial('partials/list_provinces', ['pages': pages, 'page': page, 'provinces': provinces]) }}
			</div>
		</div>
	</div>
	</div>
</div>
