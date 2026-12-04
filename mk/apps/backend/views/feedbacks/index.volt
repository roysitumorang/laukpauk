<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/feedbacks">Feedbacks</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item active" aria-current="page">Feedbacks</li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Feedbacks</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	<!-- Main Content //-->
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<thead>
				<tr>
					<th width="5%"><b>No</b></th>
					<th><b>Dari</b></th>
					<th><b>Tanggal</b></th>
					<th><b>Subject</b></th>
				</tr>
			</thead>
			<tbody>
			{% for feedback in feedbacks %}
				<tr>
					<td>{{ feedback.rank }}</td>
					<td>{{ feedback.user.mobilePhone }} / {{ feedback.user.name }}</td>
					<td>{{ feedback.createdAt }}</td>
					<td>{{ feedback.content }}</td>
				</tr>
			{% elsefor %}
			<tr>
				<td colspan="4">Belum ada data</td>
			</tr>
			{% endfor %}
			</tbody>
		</table>
	</div>
	{% if page.last > 1 %}
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == page.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/feedbacks/index/page:{{ i }}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
